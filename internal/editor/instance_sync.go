package editor

import (
	"designtool/internal/model"
)

// rootFields are the component properties its instances inherit on the
// instance layer itself; position and size stay the instance's own.
var rootFields = []string{"fills", "strokes", "stroke", "cornerRadius", "cornerRadii", "effects",
	"clipContent", "layout", "layoutGrids", "opacity", "blendMode"}

// syncDirtyComponents updates the instances of every component the
// transaction changed, repeating for components that contain them.
func (e *Editor) syncDirtyComponents(t *txn) {
	done := map[*model.Node]bool{}
	for round := 0; round < 8; round++ {
		comps := map[*model.Node]bool{}
		for n := range t.dirty {
			if e.Doc.Node(n.ID) != n {
				continue
			}
			for p := n; p != nil; p = p.Parent() {
				if p.Type == model.TypeComponent && !done[p] {
					comps[p] = true
				}
			}
		}
		if len(comps) == 0 {
			return
		}
		for c := range comps {
			done[c] = true
			for _, inst := range e.Doc.Instances(c.ID) {
				if !model.IsAncestor(c, inst) {
					e.syncInstance(inst)
				}
			}
		}
	}
}

// syncInstance rebuilds an instance from its main component, keeping
// the instance's overrides and property values.
func (e *Editor) syncInstance(inst *model.Node) {
	comp := e.Doc.Node(inst.ComponentID)
	if comp == nil {
		return
	}
	e.touch(inst)
	copyFields(inst, comp, rootFields, inst.Overrides)
	old := map[string]*model.Node{}
	for _, c := range inst.Children {
		model.Walk(c, func(n *model.Node) bool {
			// Undo and peers need the old fields when a rebuilt layer
			// replaces the same ID or disappears.
			e.touch(n)
			old[n.ID] = n
			return true
		})
	}
	e.touchKids(inst)
	for _, c := range inst.Children {
		e.Doc.Unregister(c)
	}
	kids := make([]*model.Node, 0, len(comp.Children))
	for _, c := range comp.Children {
		kids = append(kids, e.instanceCopy(inst, c, old))
	}
	inst.Children = kids
	parent := inst.Parent()
	model.LinkParents([]*model.Node{inst})
	inst.SetParent(parent)
	page := e.Doc.PageOf(inst.ID)
	for _, k := range kids {
		e.Doc.Register(k, page)
		e.touchCreated(k)
	}
	e.applyProps(inst)
	if inst.W != comp.W || inst.H != comp.H {
		e.constrainChildren(inst, comp.W, comp.H)
	}
}

// instanceCopy copies component layer src into instance inst, with IDs
// "instance/source" and the overrides of the previous copy.
func (e *Editor) instanceCopy(inst, src *model.Node, old map[string]*model.Node) *model.Node {
	c := src.Clone()
	model.Walk(c, func(n *model.Node) bool {
		n.SourceID = n.ID
		n.ID = inst.ID + "/" + n.ID
		n.Overrides = nil
		if prev := old[n.ID]; prev != nil && len(prev.Overrides) > 0 {
			copyFields(n, prev, prev.Overrides, nil)
			n.Overrides = append([]string(nil), prev.Overrides...)
		}
		return true
	})
	return c
}
