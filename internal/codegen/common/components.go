package common

import (
	"strings"

	"designtool/internal/codegen/common/naming"
	"designtool/internal/model"
)

// Components lists the main components the trees under roots need: the
// roots that are components themselves and every component an instance
// refers to, nested ones included, each once, in first-seen order.
func Components(doc *model.Document, roots []*model.Node) []*model.Node {
	var out []*model.Node
	seen := map[string]bool{}
	var visit func(n *model.Node)
	visit = func(n *model.Node) {
		model.Walk(n, func(c *model.Node) bool {
			id := ""
			switch {
			case c.Type == model.TypeComponent:
				id = c.ID
			case c.Type == model.TypeInstance:
				id = c.ComponentID
			}
			if comp := doc.Node(id); id != "" && !seen[id] && comp != nil && comp.Type == model.TypeComponent {
				seen[id] = true
				out = append(out, comp)
				visit(comp)
			}
			return true
		})
	}
	for _, r := range roots {
		visit(r)
	}
	return out
}

// PropIdent turns a component property name into a camelCase
// identifier, dropping the "#id" suffix some importers add.
func PropIdent(name string) string {
	if i := strings.IndexByte(name, '#'); i > 0 {
		name = name[:i]
	}
	return naming.CamelCase(name)
}

// ExposedProps returns the component's TEXT and BOOLEAN properties, the
// ones generated components take as parameters.
func ExposedProps(comp *model.Node) []model.ComponentPropDef {
	var out []model.ComponentPropDef
	for _, d := range comp.ComponentDefs {
		if d.Type == model.PropText || d.Type == model.PropBoolean {
			out = append(out, d)
		}
	}
	return out
}

// PropValue returns the value an instance gives property def, or its
// default.
func PropValue(inst *model.Node, def model.ComponentPropDef) string {
	if v, ok := inst.PropValues[def.Name]; ok {
		return v
	}
	return def.Default
}
