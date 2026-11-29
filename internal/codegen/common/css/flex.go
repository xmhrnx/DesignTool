package css

import (
	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/model"
)

// flex writes the flex container properties of an auto layout frame.
func (c Context) flex(s common.Style, d []Decl) []Decl {
	f := s.Flex
	if f == nil {
		return d
	}
	if f.Grid {
		return c.grid(f, d)
	}
	dir := "row"
	if f.Column {
		dir = "column"
	}
	d = append(d, Decl{"display", "flex"}, Decl{"flex-direction", dir}, Decl{"box-sizing", "border-box"})
	if f.Gap != 0 || f.GapVar != "" {
		d = append(d, Decl{"gap", c.length(f.Gap, f.GapVar)})
	}
	if f.Wrap {
		d = append(d, Decl{"flex-wrap", "wrap"})
		if f.CounterGap != 0 {
			d = append(d, Decl{"row-gap", format.Px(f.CounterGap)})
		}
	}
	if pad := c.padding(f); pad != "" {
		d = append(d, Decl{"padding", pad})
	}
	if j := JustifyValue(f.Justify); j != "flex-start" {
		d = append(d, Decl{"justify-content", j})
	}
	return append(d, Decl{"align-items", AlignValue(f.Align)})
}

// padding writes the padding shorthand, "" for none.
func (c Context) padding(f *common.Flex) string {
	if f.PaddingVar != "" {
		return c.length(f.Padding[0], f.PaddingVar)
	}
	p := f.Padding
	if p == [4]float64{} {
		return ""
	}
	if p[0] == p[1] && p[1] == p[2] && p[2] == p[3] {
		return format.Px(p[0])
	}
	if p[0] == p[2] && p[1] == p[3] {
		return format.Px(p[0]) + " " + format.Px(p[1])
	}
	return format.Px(p[0]) + " " + format.Px(p[1]) + " " + format.Px(p[2]) + " " + format.Px(p[3])
}

// JustifyValue maps a primary-axis alignment to justify-content.
func JustifyValue(a model.LayoutAlign) string {
	switch a {
	case model.AlignCenter:
		return "center"
	case model.AlignEnd:
		return "flex-end"
	case model.AlignSpaceBetween:
		return "space-between"
	}
	return "flex-start"
}

// AlignValue maps a counter-axis alignment to align-items.
func AlignValue(a model.LayoutAlign) string {
	switch a {
	case model.AlignCenter:
		return "center"
	case model.AlignEnd:
		return "flex-end"
	case model.AlignStretch:
		return "stretch"
	case model.AlignBaseline:
		return "baseline"
	}
	return "flex-start"
}
