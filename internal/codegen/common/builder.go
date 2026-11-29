package common

import (
	"designtool/internal/codegen/common/naming"
	"designtool/internal/model"
)

// Builder builds Element trees, naming classes uniquely across every
// tree it builds.
type Builder struct {
	res   *Resolver
	namer *naming.Namer
}

// NewBuilder returns a builder over doc.
func NewBuilder(doc *model.Document) *Builder {
	return &Builder{res: NewResolver(doc), namer: naming.NewNamer("-")}
}

// Resolver returns the builder's resolver.
func (b *Builder) Resolver() *Resolver { return b.res }

// Build resolves n and its subtree; root marks a top-level layer.
func (b *Builder) Build(n *model.Node, root bool) (*Element, error) {
	st, err := b.res.Resolve(n, root)
	if err != nil {
		return nil, err
	}
	el := &Element{Node: n, Style: st, Class: b.namer.Unique(naming.KebabCase(layerName(n)))}
	switch {
	case n.Type == model.TypeText && st.Text != nil:
		el.Kind = KindText
	case IsShape(n):
		el.Kind = KindShape
		p, err := ShapePath(n)
		if err != nil {
			return nil, err
		}
		el.Path = p.String()
	}
	if n.Type == model.TypeInstance {
		el.ComponentID = n.ComponentID
	}
	for _, c := range n.Children {
		ce, err := b.Build(c, false)
		if err != nil {
			return nil, err
		}
		el.Children = append(el.Children, ce)
	}
	return el, nil
}

// layerName is the name to derive identifiers from.
func layerName(n *model.Node) string {
	if n.Name != "" {
		return n.Name
	}
	return string(n.Type)
}
