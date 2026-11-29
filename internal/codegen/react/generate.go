package react

import (
	"errors"
	"strings"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/css"
	"designtool/internal/model"
)

// Generate writes a component per node in nodes and per main component
// they use.
func Generate(doc *model.Document, nodes []*model.Node, opts Options) (Result, error) {
	if doc == nil {
		return Result{}, errors.New("react: no document")
	}
	if len(nodes) == 0 {
		return Result{}, errors.New("react: nothing to export")
	}
	plan, err := common.NewPlan(doc, nodes)
	if err != nil {
		return Result{}, err
	}
	ctx := css.Context{VarNames: common.VariableNames(doc)}
	w := newWriter(doc, ctx, opts, plan.CompNames)
	for _, f := range plan.Funcs {
		if err := w.function(f); err != nil {
			return Result{}, err
		}
	}
	base := opts.FileName
	if base == "" {
		base = plan.Funcs[0].Name
	}
	return assemble(base, opts, w, ctx.VariablesCSS(doc, common.UsedVariables(doc, plan.Elements()))), nil
}

// assemble joins imports, components and the stylesheet.
func assemble(base string, opts Options, w *writer, varsCSS string) Result {
	res := Result{TSXName: base + ".tsx"}
	var head strings.Builder
	head.WriteString("import * as React from \"react\";\n")
	sheet := varsCSS
	switch {
	case opts.CSSModules:
		res.CSSName = base + ".module.css"
		sheet += strings.Join(w.rules, "")
		head.WriteString("import styles from \"./" + res.CSSName + "\";\n")
	case varsCSS != "":
		res.CSSName = base + ".css"
		head.WriteString("import \"./" + res.CSSName + "\";\n")
	}
	if res.CSSName != "" {
		res.CSS = sheet
	}
	res.TSX = head.String() + "\n" + strings.TrimRight(w.out.String(), "\n") + "\n"
	return res
}
