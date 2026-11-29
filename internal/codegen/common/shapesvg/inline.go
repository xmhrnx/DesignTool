package shapesvg

import (
	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/format"
	"designtool/internal/codegen/common/naming"
	"designtool/internal/codegen/common/svgdom"
)

// Inline returns an <svg> element drawing shape element el in a box of
// its size, for embedding in HTML or JSX. Strokes outside the box stay
// visible.
func Inline(el *common.Element, ids *naming.Namer) *svgdom.Node {
	w, h := el.Style.Width.Value, el.Style.Height.Value
	vw, vh := max(w, 1), max(h, 1)
	svg := svgdom.El("svg", "width", format.Num(vw), "height", format.Num(vh),
		"viewBox", "0 0 "+format.Num(vw)+" "+format.Num(vh), "fill", "none", "overflow", "visible")
	sh := Shape{D: el.Path, W: w, H: h, EvenOdd: el.Node.EvenOdd, Open: common.IsOpenPath(el.Node)}
	return svg.Add(Draw(sh, el.Style, ids)...)
}
