package css

import (
	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/model"
)

// outline writes a box's stroke as an outline, which, like a design
// stroke, takes no layout space and follows border-radius. The offset
// places it inside, centered on or outside the edge.
func (c Context) outline(s common.Style, d []Decl) []Decl {
	b := s.Border
	if b == nil {
		return d
	}
	kind := "solid"
	if len(b.Dashes) > 0 {
		kind = "dashed"
	}
	w := c.length(b.Width, b.WidthVar)
	d = append(d, Decl{"outline", w + " " + kind + " " + c.color(b.Color, b.ColorVar)})
	switch b.Align {
	case model.StrokeInside:
		d = append(d, Decl{"outline-offset", negate(w, b.Width, b.WidthVar, 1)})
	case model.StrokeCenter:
		d = append(d, Decl{"outline-offset", negate(w, b.Width, b.WidthVar, 0.5)})
	}
	return d
}

// negate returns -(f × w) as a CSS length.
func negate(w string, f float64, varID string, frac float64) string {
	if varID != "" {
		return "calc(" + w + " * -" + format.Num(frac) + ")"
	}
	return format.Px(-f * frac)
}

// radius writes border-radius.
func (c Context) radius(s common.Style, d []Decl) []Decl {
	if !s.HasRadius() {
		return d
	}
	if s.RadiusVar != "" || s.UniformRadius() {
		return append(d, Decl{"border-radius", c.length(s.Radii[0], s.RadiusVar)})
	}
	r := s.Radii
	return append(d, Decl{"border-radius", format.Px(r[0]) + " " + format.Px(r[1]) + " " + format.Px(r[2]) + " " + format.Px(r[3])})
}
