package react

import (
	"html"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/shapesvg"
	"designtool/internal/codegen/common/svgdom"
)

// svg writes a shape as inline JSX SVG; attrs carries its style.
func (w *writer) svg(el *common.Element, attrs string, depth int) {
	node := shapesvg.Inline(el, w.ids)
	open := "<svg"
	for _, a := range node.Attrs {
		open += " " + svgdom.AttrName(a.Name, svgdom.JSX) + `="` + html.EscapeString(a.Value) + `"`
	}
	w.line(depth, open+attrs+` aria-hidden="true">`)
	for _, c := range node.Children {
		w.out.WriteString(svgdom.Render(c, svgdom.JSX, indent, depth+1))
	}
	w.line(depth, "</svg>")
}
