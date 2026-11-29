package react

import (
	"strings"

	"designtool/internal/codegen/common/css"
	"designtool/internal/codegen/common/naming"
	"designtool/internal/model"
)

// indent is one level of TSX indentation.
const indent = "  "

// writer accumulates the module source and, for CSS modules, the rules.
type writer struct {
	doc       *model.Document
	ctx       css.Context
	opts      Options
	compNames map[string]string // component ID -> function name
	ids       *naming.Namer     // SVG def IDs
	out       strings.Builder
	rules     []string
	// props maps the property names of the component being written to
	// their identifiers; nil outside components.
	props map[string]string
}

func newWriter(doc *model.Document, ctx css.Context, opts Options, compNames map[string]string) *writer {
	return &writer{doc: doc, ctx: ctx, opts: opts, compNames: compNames, ids: naming.NewNamer("-")}
}

// line writes one indented line.
func (w *writer) line(depth int, s string) {
	w.out.WriteString(strings.Repeat(indent, depth) + s + "\n")
}
