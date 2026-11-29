package sketch

import (
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// Border settings mapped to the model's.
var (
	strokeAligns = map[int]model.StrokeAlign{
		wire.BorderCenter: model.StrokeCenter, wire.BorderInside: model.StrokeInside, wire.BorderOutside: model.StrokeOutside,
	}
	strokeCaps = map[int]model.StrokeCap{
		wire.CapButt: model.CapNone, wire.CapRound: model.CapRound, wire.CapSquare: model.CapSquare,
	}
	strokeJoins = map[int]model.StrokeJoin{
		wire.JoinMiter: model.JoinMiter, wire.JoinRound: model.JoinRound, wire.JoinBevel: model.JoinBevel,
	}
)

// stroke converts borders to stroke paints and the shared stroke
// geometry. The model has one weight and alignment per layer: the
// first enabled border sets them.
func (c *converter) stroke(n *model.Node, s *wire.Style) {
	fills := make([]wire.Fill, len(s.Borders))
	for i, b := range s.Borders {
		fills[i] = b.Fill
	}
	n.Strokes = c.paints(fills, n.W, n.H)
	if len(n.Strokes) == 0 {
		return
	}
	lead := s.Borders[0]
	for _, b := range s.Borders {
		if b.IsEnabled {
			lead = b
			break
		}
	}
	for _, b := range s.Borders {
		if b.IsEnabled && (b.Thickness != lead.Thickness || b.Position != lead.Position) {
			c.count("%d layers had borders of different thickness or position; all use the first one's")
			break
		}
	}
	n.Stroke = model.Stroke{Weight: lead.Thickness, Align: strokeAligns[lead.Position]}
	if n.Stroke.Align == "" {
		n.Stroke.Align = model.StrokeCenter
	}
	if o := s.BorderOptions; o != nil {
		if len(o.DashPattern) > 0 {
			n.Stroke.Dashes = append([]float64(nil), o.DashPattern...)
		}
		n.Stroke.Cap = strokeCaps[o.LineCapStyle]
		n.Stroke.Join = strokeJoins[o.LineJoinStyle]
	}
}
