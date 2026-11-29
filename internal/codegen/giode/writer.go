package giode

import (
	"strings"

	"designtool/internal/model"
)

// writer accumulates the generated functions.
type writer struct {
	doc       *model.Document
	compNames map[string]string
	out       strings.Builder
	// props maps the property names of the component being written to
	// parameter names; nil outside components.
	props map[string]string
	// usesStyles is set when a component merges its layout parameter.
	usesStyles bool
	// usesShowIf is set when a boolean property toggles a layer.
	usesShowIf bool
}

func newWriter(doc *model.Document, compNames map[string]string) *writer {
	return &writer{doc: doc, compNames: compNames}
}
