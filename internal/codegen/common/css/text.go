package css

import (
	"strconv"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/model"
)

// text writes typography.
func (c Context) text(s common.Style, d []Decl) []Decl {
	t := s.Text
	d = append(d, Decl{"margin", "0"})
	if t.Family != "" {
		d = append(d, Decl{"font-family", FontStack(t.Family)})
	}
	d = append(d, Decl{"font-size", c.length(t.Size, t.SizeVar)}, Decl{"font-weight", strconv.Itoa(t.Weight)})
	if t.Italic {
		d = append(d, Decl{"font-style", "italic"})
	}
	if t.LineHeight > 0 {
		d = append(d, Decl{"line-height", format.Px(t.LineHeight)})
	}
	if t.LetterSpacing != 0 {
		d = append(d, Decl{"letter-spacing", format.Px(t.LetterSpacing)})
	}
	if a := TextAlignValue(t.Align); a != "left" {
		d = append(d, Decl{"text-align", a})
	}
	d = c.textColor(t, d)
	if v := decorationValue(t.Decoration); v != "" {
		d = append(d, Decl{"text-decoration", v})
	}
	if v := caseValue(t.Case); v != "" {
		d = append(d, Decl{"text-transform", v})
	}
	ws := "pre-wrap"
	if s.Width.Mode == model.SizingHug {
		ws = "pre"
	}
	d = append(d, Decl{"white-space", ws})
	return c.vAlign(s, d)
}

// textColor writes the text color, or a gradient clipped to the glyphs.
func (c Context) textColor(t *common.Typography, d []Decl) []Decl {
	if t.Gradient != nil {
		return append(d, Decl{"background", Gradient(*t.Gradient)},
			Decl{"-webkit-background-clip", "text"}, Decl{"background-clip", "text"}, Decl{"color", "transparent"})
	}
	return append(d, Decl{"color", c.color(t.Color, t.ColorVar)})
}

// vAlign centers or bottom-aligns text in a fixed-height box.
func (c Context) vAlign(s common.Style, d []Decl) []Decl {
	if !s.Height.Fixed() || s.Text.VAlign == "" || s.Text.VAlign == model.TextTop {
		return d
	}
	j := "center"
	if s.Text.VAlign == model.TextBottom {
		j = "flex-end"
	}
	return append(d, Decl{"display", "flex"}, Decl{"flex-direction", "column"}, Decl{"justify-content", j})
}

// FontStack quotes a family and adds a generic fallback.
func FontStack(family string) string {
	return strconv.Quote(family) + ", sans-serif"
}

// TextAlignValue maps a text alignment to text-align.
func TextAlignValue(a model.TextAlign) string {
	switch a {
	case model.TextCenter:
		return "center"
	case model.TextRight:
		return "right"
	case model.TextJustify:
		return "justify"
	}
	return "left"
}

func decorationValue(d model.TextDecoration) string {
	switch d {
	case model.DecorationUnderline:
		return "underline"
	case model.DecorationStrike:
		return "line-through"
	}
	return ""
}

func caseValue(c model.TextCase) string {
	switch c {
	case model.CaseUpper:
		return "uppercase"
	case model.CaseLower:
		return "lowercase"
	case model.CaseTitle:
		return "capitalize"
	}
	return ""
}
