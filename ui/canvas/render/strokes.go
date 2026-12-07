package render

import (
	"gioui.org/op/clip"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// strokeOutline returns the path a layer's strokes follow and the width
// to stroke it with, honoring the stroke alignment.
func (pt *painter) strokeOutline(n *model.Node) (geom.Path, float64) {
	w := n.Stroke.Weight
	if w <= 0 {
		w = 1
	}
	if IsOpenPath(n) || n.Type == model.TypeVector || n.Type == model.TypeText {
		return pt.outline(n, 0), w
	}
	switch n.Stroke.Align {
	case model.StrokeInside, "":
		if n.Type.IsFrameLike() || n.Type == model.TypeRectangle || n.Type == model.TypeEllipse {
			return pt.outline(n, -w/2), w
		}
	case model.StrokeOutside:
		return pt.outline(n, w/2), w
	}
	return pt.outline(n, 0), w
}

// strokes paints a layer's stroke paints.
func (pt *painter) strokes(n *model.Node) {
	if len(n.Strokes) == 0 || n.Stroke.Weight < 0 {
		return
	}
	path, w := pt.strokeOutline(n)
	if len(path) == 0 {
		return
	}
	if bands := rectStrokeBands(n, w, pt.scale); bands != nil {
		b := path.Bounds().Inset(w)
		for _, r := range bands {
			st := pt.pushRect(r)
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
	closed := !IsOpenPath(n) && len(n.Stroke.Dashes) == 0
	st := pt.pushStroke(func() clip.PathSpec {
		if closed {
			return pathSpec(pt.ops, path)
		}
		return openPathSpec(pt.ops, path)
	}, w)
	defer st.Pop()
	b := path.Bounds().Inset(w)
	for _, p := range n.Strokes {
		if p.Visible() {
			pt.fill(p, b.W, b.H)
		}
	}
}
