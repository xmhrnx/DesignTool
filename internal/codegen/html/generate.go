package html

import (
	"errors"
	"strings"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/css"
	"designtool/internal/model"
)

// baseCSS resets the defaults generated rules rely on.
const baseCSS = `*, *::before, *::after {
  box-sizing: border-box;
}
body {
  margin: 0;
}
`

// Generate writes nodes, each as a top-level block of the page.
func Generate(doc *model.Document, nodes []*model.Node, opts Options) (Result, error) {
	if doc == nil {
		return Result{}, errors.New("html: no document")
	}
	if len(nodes) == 0 {
		return Result{}, errors.New("html: nothing to export")
	}
	b := common.NewBuilder(doc)
	els := make([]*common.Element, 0, len(nodes))
	for _, n := range nodes {
		el, err := b.Build(n, true)
		if err != nil {
			return Result{}, err
		}
		els = append(els, el)
	}
	ctx := css.Context{VarNames: common.VariableNames(doc)}
	w := newWriter(doc, ctx, opts)
	for _, el := range els {
		w.element(el, 2)
	}
	var sheet strings.Builder
	sheet.WriteString(baseCSS)
	sheet.WriteString(ctx.VariablesCSS(doc, common.UsedVariables(doc, els)))
	for _, r := range w.rules {
		sheet.WriteString(r)
	}
	title := opts.Title
	if title == "" {
		title = nodes[0].Name
	}
	body := w.body.String()
	return Result{
		HTML:     page(title, linkTag(opts.Stylesheet), body),
		CSS:      sheet.String(),
		Combined: page(title, "<style>\n"+sheet.String()+"</style>", body),
	}, nil
}
