package html

import (
	"html"
	"strings"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/css"
	"designtool/internal/codegen/common/naming"
	"designtool/internal/codegen/common/shapesvg"
	"designtool/internal/codegen/common/svgdom"
	"designtool/internal/model"
)

// indent is one level of HTML indentation.
const indent = "  "

// writer accumulates the body markup and the CSS rules.
type writer struct {
	doc   *model.Document
	ctx   css.Context
	opts  Options
	ids   *naming.Namer
	body  strings.Builder
	rules []string
}

func newWriter(doc *model.Document, ctx css.Context, opts Options) *writer {
	return &writer{doc: doc, ctx: ctx, opts: opts, ids: naming.NewNamer("-")}
}

// element writes el and its subtree at depth; hidden layers are skipped.
func (w *writer) element(el *common.Element, depth int) {
	if el.Style.Hidden {
		return
	}
	class := w.opts.ClassPrefix + el.Class
	if decls := w.ctx.Declarations(el); len(decls) > 0 {
		w.rules = append(w.rules, css.Rule("."+class, decls))
	}
	pad := strings.Repeat(indent, depth-2)
	attrs := ` class="` + html.EscapeString(class) + `"` + w.extraAttrs(el)
	switch el.Kind {
	case common.KindText:
		tag := textTag(el, w.opts.NoHeadings)
		w.body.WriteString(pad + "<" + tag + attrs + ">" + html.EscapeString(el.Style.Text.Content) + "</" + tag + ">\n")
	case common.KindShape:
		svg := shapesvg.Inline(el, w.ids)
		svg.Attrs = append([]svgdom.Attr{{Name: "class", Value: class}}, svg.Attrs...)
		svg.Set("aria-hidden", "true")
		w.body.WriteString(svgdom.Render(svg, svgdom.SVG, indent, depth-2))
	default:
		if len(el.Children) == 0 {
			w.body.WriteString(pad + "<div" + attrs + "></div>\n")
			return
		}
		w.body.WriteString(pad + "<div" + attrs + ">\n")
		for _, c := range el.Children {
			w.element(c, depth+1)
		}
		w.body.WriteString(pad + "</div>\n")
	}
}

// extraAttrs writes data-mode and data-component attributes.
func (w *writer) extraAttrs(el *common.Element) string {
	var s string
	if m := css.ModeAttr(el.Style.Modes); m != "" {
		s += ` data-mode="` + html.EscapeString(m) + `"`
	}
	if comp := w.doc.Node(el.ComponentID); el.IsInstance() && comp != nil {
		s += ` data-component="` + html.EscapeString(naming.PascalCase(comp.Name)) + `"`
	}
	return s
}
