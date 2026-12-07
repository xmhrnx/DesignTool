package render

import (
	"math"
	"time"

	"gioui.org/op"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Scene draws pages, caching each top-level layer's recording.
type Scene struct {
	// Outline draws every layer as a hairline outline, ignoring fills
	// and effects, to see structure and hidden overlaps.
	Outline bool
	Text    *TextEngine
	// Density is screen pixels per dp, so the level of detail follows
	// the zoom the user sees, whatever the display.
	Density  float64
	images   *imageCache
	paths    pathCache
	entries  map[*model.Node]*entry
	frame    int
	zoom     float64   // the last zoom drawn at
	zoomedAt time.Time // when it changed
}

// entry is the cached recording of one top-level layer.
type entry struct {
	rev       uint64
	skip      *model.Node
	ops       op.Ops
	call      op.CallOp
	used      int
	bounds    geom.Rect
	boundsRev uint64
	hasBounds bool
	outline   float64   // the hairline width it was recorded with, 0 for normal
	scale     float64   // device pixels per unit it was recorded at
	region    geom.Rect // the page area it holds, empty for all of it
}

// evictAfter is how many frames an unused recording is kept.
const evictAfter = 300

// NewScene returns an empty scene.
func NewScene() *Scene {
	return &Scene{Text: NewTextEngine(), images: newImageCache(), entries: map[*model.Node]*entry{}}
}

// settleAfter is how long the zoom must stay put before recordings are
// redone at it; until then they're drawn scaled from the last zoom.
const settleAfter = 120 * time.Millisecond

// Draw adds the page's layers to ops under transform view (document to
// screen pixels, a scale and an offset), skipping those outside visible
// (document units). skip is a layer to leave out, such as text being
// edited. It returns how many layers it drew and, while recordings
// wait for the zoom to settle, when to draw again.
func (s *Scene) Draw(ops *op.Ops, doc *model.Document, page *model.Page, view geom.Affine, visible geom.Rect, skip *model.Node) (int, time.Time) {
	s.frame++
	now := time.Now()
	if view.A != s.zoom {
		s.zoom, s.zoomedAt = view.A, now
	}
	settled := now.Sub(s.zoomedAt) >= settleAfter
	var again time.Time
	drawn := 0
	for _, n := range page.Children {
		if n.Hidden {
			continue
		}
		e := s.entries[n]
		if e == nil {
			e = &entry{}
			s.entries[n] = e
		}
		if !e.hasBounds || e.boundsRev != n.Rev() {
			e.bounds, e.boundsRev, e.hasBounds = paintBounds(n), n.Rev(), true
		}
		e.used = s.frame
		if !e.bounds.Intersects(visible) {
			continue
		}
		sk := skip
		if sk != nil && sk != n && !model.IsAncestor(n, sk) {
			sk = nil
		}
		hair := 0.0
		if s.Outline {
			hair = 1 / math.Max(view.A, 1e-6)
		}
		region := geom.Rect{}
		if pad := max(visible.W, visible.H) / 2; !visible.Inset(pad).ContainsRect(e.bounds) {
			region = visible.Inset(pad)
		}
		moved := e.region.W > 0 && !e.region.ContainsRect(visible.Intersect(e.bounds))
		stale := e.call == (op.CallOp{}) || e.rev != n.Rev() || e.skip != sk || moved
		rezoom := e.scale != view.A
		switch {
		case stale || (rezoom && settled):
			s.record(e, doc, n, sk, hair, view.A, region)
		case rezoom:
			again = s.zoomedAt.Add(settleAfter)
		}
		// The recording is in device pixels at its own zoom: drawn at that
		// zoom it only moves, which keeps rectangles on Gio's fast path.
		k := view.A / e.scale
		t := op.Affine(affine(geom.Affine{A: k, D: k, E: view.E, F: view.F})).Push(ops)
		e.call.Add(ops)
		t.Pop()
		e.used = s.frame
		drawn++
	}
	s.evict()
	return drawn, again
}

// record draws n into e's ops in device pixels at scale (per page
// unit), limited to region (page coordinates; empty for all of n).
func (s *Scene) record(e *entry, doc *model.Document, n *model.Node, skip *model.Node, hair, scale float64, region geom.Rect) {
	e.ops.Reset()
	m := op.Record(&e.ops)
	pt := painter{ops: &e.ops, doc: doc, images: s.images, hairline: hair, scale: scale, region: region,
		m: parentWorld(n), dev: geom.Scale(scale, scale), paths: &s.paths}
	pt.skipPx, pt.boxPx = cutoffs(scale / s.pxPerDp())
	pt.drawNode(n, s.Text, skip)
	pt.flush()
	e.call = m.Stop()
	e.rev, e.skip, e.outline, e.scale, e.region = n.Rev(), skip, hair, scale, region
}

// parentWorld is the page transform of n's parent.
func parentWorld(n *model.Node) geom.Affine {
	if p := n.Parent(); p != nil {
		return p.WorldTransform()
	}
	return geom.Identity
}

func (s *Scene) evict() {
	if s.frame%60 != 0 {
		return
	}
	for n, e := range s.entries {
		if s.frame-e.used > evictAfter {
			delete(s.entries, n)
		}
	}
}

// Invalidate drops every recording, after the fonts changed.
func (s *Scene) Invalidate() { s.entries = map[*model.Node]*entry{} }

// paintBounds is a layer's page box grown by its shadows and strokes.
func paintBounds(n *model.Node) geom.Rect {
	b := n.WorldBounds()
	grow := n.Stroke.Weight
	for _, e := range n.Effects {
		if e.Type == model.EffectDropShadow {
			grow = max(grow, e.Radius+e.Spread+max(abs(e.OffsetX), abs(e.OffsetY)))
		}
	}
	if !n.ClipContent {
		for _, c := range n.Children {
			b = b.Union(paintBounds(c))
		}
	}
	return b.Inset(grow)
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

// DrawNode adds one top-level layer to ops under view (its page
// coordinates to screen pixels), using the same cached recording as the
// page. For presenting single frames.
func (s *Scene) DrawNode(ops *op.Ops, doc *model.Document, n *model.Node, view geom.Affine) {
	s.frame++
	e := s.entries[n]
	if e == nil {
		e = &entry{}
		s.entries[n] = e
	}
	if e.call == (op.CallOp{}) || e.rev != n.Rev() || e.skip != nil || e.outline != 0 || e.scale != view.A || e.region.W > 0 {
		s.record(e, doc, n, nil, 0, view.A, geom.Rect{})
	}
	e.used = s.frame
	t := op.Affine(affine(geom.Affine{A: 1, D: 1, E: view.E, F: view.F})).Push(ops)
	e.call.Add(ops)
	t.Pop()
}

// pxPerDp is the display's density the zoom is measured against: the
// recording scale is screen pixels per unit, the zoom percentage dp.
func (s *Scene) pxPerDp() float64 {
	if s.Density <= 0 {
		return 1
	}
	return s.Density
}
