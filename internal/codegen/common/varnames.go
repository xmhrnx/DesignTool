package common

import (
	"strings"

	"designtool/internal/codegen/common/naming"
	"designtool/internal/model"
)

// VariableNames maps each variable ID of doc to a unique kebab-case name
// for CSS custom properties: "color/bg/primary" -> "color-bg-primary".
func VariableNames(doc *model.Document) map[string]string {
	namer := naming.NewNamer("-")
	out := make(map[string]string, len(doc.Variables))
	for _, v := range doc.Variables {
		out[v.ID] = namer.Unique(naming.KebabCase(strings.ReplaceAll(v.Name, "/", " ")))
	}
	return out
}
