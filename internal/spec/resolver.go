package spec

import (
	"strings"

	"designtool/internal/model"
)

// Resolver looks up the components and variables a spec refers to.
type Resolver interface {
	ComponentID(nameOrID string) (string, bool)
	VariableID(nameOrID string) (string, bool)
}

// DocResolver resolves names against a document.
type DocResolver struct{ Doc *model.Document }

// ComponentID finds a main component by ID or name.
func (d DocResolver) ComponentID(s string) (string, bool) {
	if d.Doc == nil {
		return "", false
	}
	if n := d.Doc.Node(s); n != nil && n.Type == model.TypeComponent {
		return n.ID, true
	}
	for _, c := range d.Doc.Components() {
		if strings.EqualFold(c.Name, s) {
			return c.ID, true
		}
	}
	return "", false
}

// VariableID finds a variable by ID or name.
func (d DocResolver) VariableID(s string) (string, bool) {
	if d.Doc == nil {
		return "", false
	}
	if v := d.Doc.Variable(s); v != nil {
		return v.ID, true
	}
	return "", false
}
