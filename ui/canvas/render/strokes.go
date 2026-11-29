package render

import (
	"gioui.org/op/clip"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// strokeOutline returns the path a layer's strokes follow and the width
// to stroke it with, honoring the stroke alignment.
func strokeOutline(n *model.Node) (geom.Path, float64) {
	w := n.Stroke.Weight
	if w <= 0 {
		w = 1
	}
	if IsOpenPath(n) || n.Type == model.TypeVector || n.Type == model.TypeText {
		return Outline(n, 0), w
	}
	switch n.Stroke.Align {
	case model.StrokeInside, "":
		if n.Type.IsFrameLike() || n.Type == model.TypeRectangle || n.Type == model.TypeEllipse {
			return Outline(n, -w/2), w
		}
	case model.StrokeOutside:
		return Outline(n, w/2), w
	}
	return Outline(n, 0), w
}

// strokes paints a layer's stroke paints.
func (pt *painter) strokes(n *model.Node) {
	if len(n.Strokes) == 0 || n.Stroke.Weight < 0 {
		return
	}
	path, w := strokeOutline(n)
	if len(path) == 0 {
		return
	}
	if bands := rectStrokeBands(n, w); bands != nil {
		b := path.Bounds().Inset(w)
		for _, r := range bands {
			st := pushRect(pt.ops, r)
			for _, p := range n.Strokes {
				if p.Visible() {
					pt.fill(p, b.W, b.H)
				}
			}
			st.Pop()
		}
		return
	}
	if len(n.Stroke.Dashes) > 0 {
		path = geom.Dash(geom.Flatten(path, 0.25), n.Stroke.Dashes)
	}
	spec := openPathSpec(pt.ops, path)
	if !IsOpenPath(n) && len(n.Stroke.Dashes) == 0 {
		spec = pathSpec(pt.ops, path)
	}
	st := clip.Stroke{Path: spec, Width: float32(w)}.Op().Push(pt.ops)
	defer st.Pop()
	b := path.Bounds().Inset(w)
	for _, p := range n.Strokes {
		if p.Visible() {
			pt.fill(p, b.W, b.H)
		}
	}
}
