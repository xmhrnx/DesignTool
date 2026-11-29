package giode

import (
	"strconv"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
)

// textFields writes a text's typography.
func textFields(s common.Style) []field {
	t := s.Text
	f := []field{{"Color", color(t.Color)}, {"FontSize", format.Num(t.Size)}, {"FontWeight", fontWeight(t.Weight)}}
	if t.Family != "" {
		f = append(f, field{"FontFamily", strconv.Quote(t.Family)})
	}
	if t.Italic {
		f = append(f, field{"FontStyle", "giode.FontStyleItalic"})
	}
	if t.LineHeight > 0 {
		f = append(f, field{"LineHeight", format.Num(t.LineHeight)})
	}
	optional := []struct{ name, value string }{
		{"TextAlign", textAlign(t.Align)}, {"TextDecoration", decoration(t.Decoration)}, {"TextTransform", textCase(t.Case)},
	}
	for _, o := range optional {
		if o.value != "" {
			f = append(f, field{o.name, o.value})
		}
	}
	return append(f, opacityFields(s)...)
}
