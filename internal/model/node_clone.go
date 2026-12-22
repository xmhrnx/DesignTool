package model

import "maps"

// Clone deep-copies the node and its subtree. IDs are kept; parent links
// inside the copy point into the copy, and the root has no parent.
func (n *Node) Clone() *Node {
	c := *n
	c.parent = nil
	c.Fills = clonePaints(n.Fills)
	c.Strokes = clonePaints(n.Strokes)
	c.Stroke.Dashes = cloneSlice(n.Stroke.Dashes)
	c.Effects = cloneSlice(n.Effects)
	c.LayoutGrids = cloneSlice(n.LayoutGrids)
	c.Interactions = cloneSlice(n.Interactions)
	c.Exports = cloneSlice(n.Exports)
	c.Overrides = cloneSlice(n.Overrides)
	c.ComponentDefs = cloneSlice(n.ComponentDefs)
	c.VariantProps = maps.Clone(n.VariantProps)
	c.PropValues = maps.Clone(n.PropValues)
	c.PropRefs = maps.Clone(n.PropRefs)
	c.Bindings = maps.Clone(n.Bindings)
	c.VariableModes = maps.Clone(n.VariableModes)
	c.Data = maps.Clone(n.Data)
	if n.Opacity != nil {
		v := *n.Opacity
		c.Opacity = &v
	}
	if n.CornerRadii != nil {
		v := *n.CornerRadii
		c.CornerRadii = &v
	}
	if n.Connector != nil {
		k := *n.Connector
		if k.Origin != nil {
			o := *k.Origin
			k.Origin = &o
		}
		c.Connector = &k
	}
	if n.Text != nil {
		t := *n.Text
		c.Text = &t
	}
	if n.Layout != nil {
		l := *n.Layout
		c.Layout = &l
	}
	if n.Children != nil {
		c.Children = make([]*Node, len(n.Children))
		for i, ch := range n.Children {
			cc := ch.Clone()
			cc.parent = &c
			c.Children[i] = cc
		}
	}
	return &c
}

// CloneShallow copies the node without its children, for undo records.
func (n *Node) CloneShallow() *Node {
	kids := n.Children
	n.Children = nil
	c := n.Clone()
	n.Children = kids
	return c
}

func cloneSlice[T any](s []T) []T {
	if s == nil {
		return nil
	}
	return append([]T(nil), s...)
}

func clonePaints(src []Paint) []Paint {
	paints := cloneSlice(src)
	for i := range paints {
		paints[i].Stops = cloneSlice(src[i].Stops)
	}
	return paints
}
