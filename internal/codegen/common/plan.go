package common

import (
	"designtool/internal/codegen/common/naming"
	"designtool/internal/model"
)

// Func is one generated function or component: the exported layer or
// main component it renders, under a unique PascalCase name.
type Func struct {
	Name string
	El   *Element
	// Comp is the main component rendered, nil for a plain layer.
	Comp *model.Node
}

// Plan is the set of functions a code generator writes.
type Plan struct {
	// Funcs lists the exported layers first, then the components.
	Funcs []Func
	// CompNames maps component IDs to their function names.
	CompNames map[string]string
}

// NewPlan builds element trees for nodes and the main components they
// use, naming each function uniquely. reserved names are never used.
func NewPlan(doc *model.Document, nodes []*model.Node, reserved ...string) (Plan, error) {
	b := NewBuilder(doc)
	names := naming.NewNamer("")
	for _, r := range reserved {
		names.Reserve(r)
	}
	p := Plan{CompNames: map[string]string{}}
	var comps []Func
	for _, c := range Components(doc, nodes) {
		el, err := b.Build(c, true)
		if err != nil {
			return Plan{}, err
		}
		name := names.Unique(naming.PascalCase(c.Name))
		p.CompNames[c.ID] = name
		comps = append(comps, Func{Name: name, El: el, Comp: c})
	}
	for _, n := range nodes {
		if n.Type == model.TypeComponent {
			continue
		}
		el, err := b.Build(n, true)
		if err != nil {
			return Plan{}, err
		}
		p.Funcs = append(p.Funcs, Func{Name: names.Unique(naming.PascalCase(n.Name)), El: el})
	}
	p.Funcs = append(p.Funcs, comps...)
	return p, nil
}

// Elements returns the root element of every function.
func (p Plan) Elements() []*Element {
	out := make([]*Element, len(p.Funcs))
	for i, f := range p.Funcs {
		out[i] = f.El
	}
	return out
}
