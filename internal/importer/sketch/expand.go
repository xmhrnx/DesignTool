package sketch

import "designtool/internal/model"

// expandInstances links every instance to its component and fills in
// its children.
func (c *converter) expandInstances() {
	for _, n := range c.instances {
		c.expand(n)
	}
}

// expand links one instance and copies its master's layers into it,
// expanding nested instances of the master first, then applies the
// instance's overrides.
func (c *converter) expand(n *model.Node) {
	p := c.pending[n]
	if p == nil || p.state == stateDone {
		return
	}
	if p.state == stateExpanding {
		c.warnf("symbol %s contains an instance of itself; the nested instance was left empty", p.symbolID)
		return
	}
	p.state = stateExpanding
	defer func() { p.state = stateDone }()
	m := c.masters[p.symbolID]
	if m == nil {
		c.count("%d instances use symbols that are not in this file; they were kept unlinked and empty")
		return
	}
	comp := m.node
	n.ComponentID = comp.ID
	model.WalkAll(comp.Children, func(k *model.Node) bool {
		if k.Type == model.TypeInstance {
			c.expand(k)
		}
		return true
	})
	for _, k := range comp.Children {
		n.Children = append(n.Children, instanceCopy(n, k))
	}
	if m.includeBackground && len(n.Fills) == 0 && len(comp.Fills) > 0 {
		n.Fills = append([]model.Paint(nil), comp.Fills...)
	}
	n.ClipContent = comp.ClipContent
	if n.Layout == nil && comp.Layout != nil {
		l := *comp.Layout
		n.Layout = &l
	}
	if n.W != comp.W || n.H != comp.H {
		c.count("%d instances are sized differently from their symbol; their layers keep the symbol's positions")
	}
	c.applyOverrides(n, p.overrides)
}

// instanceCopy copies component layer src into instance inst, with the
// editor's instance-child IDs ("instance/source") and SourceID links.
func instanceCopy(inst, src *model.Node) *model.Node {
	cp := src.Clone()
	model.Walk(cp, func(k *model.Node) bool {
		k.SourceID = k.ID
		k.ID = inst.ID + "/" + k.ID
		k.Overrides = nil
		return true
	})
	return cp
}
