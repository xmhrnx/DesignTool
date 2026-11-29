package css

import (
	"strings"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
)

// effects writes shadows, blurs, opacity and blending. Text gets
// text-shadow and shapes a drop-shadow filter, since box-shadow would
// shadow their box rather than their glyphs or outline.
func (c Context) effects(el *common.Element, d []Decl) []Decl {
	s := el.Style
	var filters []string
	var shadows []string
	for _, sh := range s.Shadows {
		switch {
		case el.Kind == common.KindText && !sh.Inset:
			shadows = append(shadows, format.Px(sh.X)+" "+format.Px(sh.Y)+" "+format.Px(sh.Blur)+" "+sh.Color.CSS())
		case el.Kind == common.KindShape && !sh.Inset:
			filters = append(filters, "drop-shadow("+format.Px(sh.X)+" "+format.Px(sh.Y)+" "+format.Px(sh.Blur)+" "+sh.Color.CSS()+")")
		case el.Kind == common.KindBox:
			shadows = append(shadows, BoxShadow(sh))
		}
	}
	if len(shadows) > 0 {
		prop := "box-shadow"
		if el.Kind == common.KindText {
			prop = "text-shadow"
		}
		d = append(d, Decl{prop, strings.Join(shadows, ", ")})
	}
	if s.Blur > 0 {
		filters = append(filters, "blur("+format.Px(s.Blur)+")")
	}
	if len(filters) > 0 {
		d = append(d, Decl{"filter", strings.Join(filters, " ")})
	}
	if s.BackdropBlur > 0 {
		d = append(d, Decl{"backdrop-filter", "blur(" + format.Px(s.BackdropBlur) + ")"})
	}
	if s.Opacity < 1 || s.OpacityVar != "" {
		d = append(d, Decl{"opacity", c.number(s.Opacity, s.OpacityVar)})
	}
	if s.BlendMode != "" {
		d = append(d, Decl{"mix-blend-mode", s.BlendMode})
	}
	return d
}

// BoxShadow writes one box-shadow value.
func BoxShadow(sh common.Shadow) string {
	v := format.Px(sh.X) + " " + format.Px(sh.Y) + " " + format.Px(sh.Blur) + " " + format.Px(sh.Spread) + " " + sh.Color.CSS()
	if sh.Inset {
		v = "inset " + v
	}
	return v
}
