package svg

import (
	"designtool/internal/geom"
	"designtool/internal/importer/svg/transform"
	"designtool/internal/importer/svg/units"
	"designtool/internal/model"
)

// caps and joins map SVG stroke values to the model's.
var (
	caps = map[string]model.StrokeCap{
		"butt": model.CapNone, "round": model.CapRound, "square": model.CapSquare,
	}
	joins = map[string]model.StrokeJoin{
		"miter": model.JoinMiter, "miter-clip": model.JoinMiter, "arcs": model.JoinMiter,
		"round": model.JoinRound, "bevel": model.JoinBevel,
	}
)

// applyStroke sets the stroke paints and geometry of n, scaling widths
// and dashes by ctm.
func (c *converter) applyStroke(n *model.Node, st props, box geom.Rect, ctm geom.Affine) {
	paints := c.paints(st.get("stroke", "none"), st.opacity("stroke-opacity"), st, box, ctm)
	if len(paints) == 0 {
		return
	}
	scale := transform.MeanScale(ctm)
	weight := units.LengthOr(st.get("stroke-width", "1"), c.viewW, 1) * scale
	if weight <= 0 {
		return
	}
	n.Strokes = paints
	n.Stroke = model.Stroke{
		Weight: weight, Align: model.StrokeCenter,
		Cap:  caps[st.get("stroke-linecap", "butt")],
		Join: joins[st.get("stroke-linejoin", "miter")],
	}
	if d := st.get("stroke-dasharray", "none"); d != "none" {
		dashes := units.Numbers(d)
		if len(dashes)%2 == 1 {
			dashes = append(dashes, dashes...)
		}
		for i := range dashes {
			dashes[i] *= scale
		}
		if len(dashes) > 0 {
			n.Stroke.Dashes = dashes
		}
	}
}
