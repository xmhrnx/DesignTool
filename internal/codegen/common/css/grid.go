package css

import (
	"strconv"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/model"
)

// grid writes the CSS grid properties of a grid-layout frame.
func (c Context) grid(f *common.Flex, d []Decl) []Decl {
	d = append(d, Decl{"display", "grid"}, Decl{"box-sizing", "border-box"},
		Decl{"grid-template-columns", "repeat(" + strconv.Itoa(max(1, f.Columns)) + ", minmax(0, 1fr))"})
	if f.Rows > 0 {
		d = append(d, Decl{"grid-template-rows", "repeat(" + strconv.Itoa(f.Rows) + ", minmax(0, 1fr))"})
	}
	if f.Gap != 0 || f.GapVar != "" {
		d = append(d, Decl{"column-gap", c.length(f.Gap, f.GapVar)})
	}
	if f.CounterGap != 0 {
		d = append(d, Decl{"row-gap", format.Px(f.CounterGap)})
	}
	if pad := c.padding(f); pad != "" {
		d = append(d, Decl{"padding", pad})
	}
	return append(d, Decl{"justify-items", gridAlign(f.Justify)}, Decl{"align-items", gridAlign(f.Align)})
}

// gridAlign maps an alignment to justify-items / align-items.
func gridAlign(a model.LayoutAlign) string {
	switch a {
	case model.AlignCenter:
		return "center"
	case model.AlignEnd:
		return "end"
	case model.AlignStretch:
		return "stretch"
	}
	return "start"
}
