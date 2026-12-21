package render

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"gioui.org/op"

	"designtool/internal/geom"
	"designtool/internal/model"
)

func TestSceneCullingDuringEdits(t *testing.T) {
	doc := gridDocument(513, 27, model.TypeRectangle, false)
	page := doc.Pages[0]
	s := NewScene()
	var ops op.Ops
	check := func(view geom.Rect) {
		t.Helper()
		ops.Reset()
		drawn, _ := s.Draw(&ops, doc, page, geom.Identity, view, nil)
		var want []*model.Node
		for _, n := range page.Children {
			if !n.Hidden && paintBounds(n).Intersects(view) {
				want = append(want, n)
			}
		}
		if drawn != len(want) || !slices.Equal(s.VisibleLayers(), want) {
			t.Fatalf("wrong order or visibility for %v, got %d, want %d", view, drawn, len(want))
		}
	}
	check(geom.R(0, 0, 24, 24))
	if len(s.entries) != 1 {
		t.Fatal("allocated recordings for invisible layers")
	}
	for i := range 256 {
		j := i * 37 % len(page.Children)
		n := page.Children[j]
		n.Hidden = i%5 == 0
		n.Rotation = float64(i)
		n.X -= 100
		n.Stroke.Weight = 10
		page.Children[0], page.Children[j] = n, page.Children[0]
		n.Touch(doc.Bump())
		page.Touch(doc.Rev())
		check(geom.R(float64(i*13%800), float64(i*29%600), 135, 120))
	}
	page.Children = page.Children[:3]
	page.Touch(doc.Bump())
	check(geom.R(-100, 0, 1000, 1000))
}

func TestSceneZoomOutlineAndClipping(t *testing.T) {
	doc := gridDocument(2, 2, model.TypeRectangle, true)
	page := doc.Pages[0]
	frame := page.Children[0]
	frame.W = 24
	s := NewScene()
	var ops op.Ops
	draw := func(scale float64) time.Time {
		ops.Reset()
		_, again := s.Draw(&ops, doc, page, geom.Scale(scale, scale), geom.R(34, 0, 10, 12), nil)
		return again
	}
	draw(1)
	if len(s.entries) != 0 {
		t.Fatal("child outside clipped frame was visible")
	}
	frame.ClipContent = false
	frame.Touch(doc.Bump())
	page.Touch(doc.Rev())
	draw(1)
	e := s.entries[frame]
	if e == nil {
		t.Fatal("unclipped child missing")
	}
	s.Outline = true
	draw(1)
	if e.outline != 1 {
		t.Fatal("stale recording after outline toggle")
	}
	if draw(2).IsZero() || e.scale != 1 {
		t.Fatal("expected scaled recording during zoom")
	}
	s.zoomedAt = time.Now().Add(-2 * settleAfter)
	if !draw(2).IsZero() || e.scale != 2 || e.outline != 0.5 {
		t.Fatal("zoom did not settle")
	}
	s.Outline = false
	draw(2)
	if e.outline != 0 {
		t.Fatal("outline recording survived toggle")
	}
}

func TestSceneSharedImageLifetime(t *testing.T) {
	doc := imageDocument(t, 2)
	page := doc.Pages[0]
	a, b := page.Children[0], page.Children[1]
	b.Fills = a.Fills
	s := NewScene()
	var ops op.Ops
	draw := func(n *model.Node) {
		ops.Reset()
		s.DrawNode(&ops, doc, n, geom.Identity)
	}
	draw(a)
	draw(b)
	img := s.images.ops[a.ID]
	if img == nil || img.refs != 2 || s.images.bytes != 1<<20 {
		t.Fatal("image upload not shared")
	}
	a.Touch(doc.Bump())
	draw(a)
	if img != s.images.ops[a.ID] || img.refs != 2 {
		t.Fatal("editing re-decoded shared image")
	}
	for range 16 {
		draw(b)
	}
	if img.refs != 1 || s.entries[a] != nil {
		t.Fatal("presentation retained offscreen image")
	}
	b.Fills = nil
	b.Touch(doc.Bump())
	draw(b)
	if s.images.bytes != 0 || len(s.images.ops) > 0 {
		t.Fatal("removed image retained")
	}
}

func TestScenePanAndSwapStress(t *testing.T) {
	if testing.Short() {
		t.Skip("large page traversal")
	}
	s := NewScene()
	var ops op.Ops
	for i := range 4 {
		doc := gridDocument(10000, 100, model.TypeVector, false)
		page := doc.Pages[0]
		for j := range 1000 {
			ops.Reset()
			x, y := float64(j%95)*32, float64((j*7)%95)*32
			scale := []float64{1, 0.5, 0.25}[j%3]
			view := geom.Scale(scale, scale).Mul(geom.Translate(-x, -y))
			count, _ := s.Draw(&ops, doc, page, view, geom.R(x, y, 150, 150), nil)
			if count != 25 || len(s.entries) > 25*(evictAfter+8) || (j == 0 && len(s.entries) != 25) {
				t.Fatalf("document %d, frame %d, drawn %d retained %d", i, j, count, len(s.entries))
			}
		}
		if len(s.paths.paths) != 3 {
			t.Fatalf("duplicate vector paths: %d", len(s.paths.paths))
		}
	}
}

func TestPathCacheBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("cache capacity")
	}
	var c pathCache
	n := &model.Node{Type: model.TypeVector}
	for i := range maxPaths + 100 {
		n.PathData = "M0 0L" + strconv.Itoa(i) + " 0Z"
		c.get(n, 0)
	}
	if len(c.paths) != maxPaths || c.bytes > maxPathBytes {
		t.Fatal("cache exceeded budget")
	}
	if _, ok := c.paths[pathKey{"M0 0L0 0Z", 0}]; ok {
		t.Fatal("oldest path not evicted")
	}
}

func TestZoomInDropsExcessRecordings(t *testing.T) {
	doc := gridDocument(maxOffscreen+10, 100, model.TypeRectangle, false)
	s := NewScene()
	var ops op.Ops
	page := doc.Pages[0]
	s.Draw(&ops, doc, page, geom.Identity, geom.R(0, 0, 3200, 3200), nil)
	if len(s.entries) != len(page.Children) {
		t.Fatal("evicted visible layers")
	}
	ops.Reset()
	s.Draw(&ops, doc, page, geom.Scale(16, 16), geom.R(0, 0, 24, 24), nil)
	if len(s.entries) != 1 {
		t.Fatalf("still caching %d layers after zoom", len(s.entries))
	}
}
