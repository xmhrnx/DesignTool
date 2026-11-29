package render

import (
	"math"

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
	images  *imageCache
	entries map[*model.Node]*entry
	frame   int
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
	outline   float64 // the hairline width it was recorded with, 0 for normal
}

// evictAfter is how many frames an unused recording is kept.
const evictAfter = 300

// NewScene returns an empty scene.
func NewScene() *Scene {
	return &Scene{Text: NewTextEngine(), images: newImageCache(), entries: map[*model.Node]*entry{}}
}

// Draw adds the page's layers to ops under transform view (document to
// screen pixels), skipping those outside visible (document units).
// skip is a layer to leave out, such as text being edited.
func (s *Scene) Draw(ops *op.Ops, doc *model.Document, page *model.Page, view geom.Affine, visible geom.Rect, skip *model.Node) int {
	s.frame++
	t := op.Affine(affine(view)).Push(ops)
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
		if e.call == (op.CallOp{}) || e.rev != n.Rev() || e.skip != sk || e.outline != hair {
			s.record(e, doc, n, sk, hair)
		}
		e.used = s.frame
		e.call.Add(ops)
		drawn++
	}
	t.Pop()
	s.evict()
	return drawn
}

func (s *Scene) record(e *entry, doc *model.Document, n *model.Node, skip *model.Node, hair float64) {
	e.ops.Reset()
	m := op.Record(&e.ops)
	pt := painter{ops: &e.ops, doc: doc, images: s.images, hairline: hair}
	pt.drawNode(n, s.Text, skip)
	e.call = m.Stop()
	e.rev, e.skip, e.outline = n.Rev(), skip, hair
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
	if e.call == (op.CallOp{}) || e.rev != n.Rev() || e.skip != nil || e.outline != 0 {
		s.record(e, doc, n, nil, 0)
	}
	e.used = s.frame
	t := op.Affine(affine(view)).Push(ops)
	e.call.Add(ops)
	t.Pop()
}
