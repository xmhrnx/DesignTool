package editor

import (
	"fmt"

	"designtool/internal/model"
)

// CreateComponent turns the selection into a main component: a single
// frame becomes one, anything else is wrapped in a new component.
func (e *Editor) CreateComponent() (*model.Node, error) {
	sel := e.TopLevelSelection()
	if len(sel) == 0 {
		return nil, fmt.Errorf("nothing selected")
	}
	e.Begin("Create component")
	defer e.Commit()
	if len(sel) == 1 && sel[0].Type == model.TypeFrame {
		n := sel[0]
		e.touch(n)
		n.Type = model.TypeComponent
		return n, nil
	}
	if len(sel) == 1 && (sel[0].Type == model.TypeComponent || sel[0].Type == model.TypeInstance) {
		return nil, fmt.Errorf("%q is already a component or an instance", sel[0].Name)
	}
	g, err := e.Group(true)
	if err != nil {
		return nil, err
	}
	e.touch(g)
	g.Type = model.TypeComponent
	g.Name = "Component"
	if len(sel) == 1 {
		g.Name = sel[0].Name
	}
	return g, nil
}

// CreateInstance places an instance of component compID in parent (nil
// for the page) at (x, y) in the parent's coordinates.
func (e *Editor) CreateInstance(compID string, parent *model.Node, x, y float64) (*model.Node, error) {
	comp := e.Doc.Node(compID)
	if comp == nil || comp.Type != model.TypeComponent {
		return nil, fmt.Errorf("component %q not found", compID)
	}
	if parent != nil && (parent == comp || model.IsAncestor(comp, parent)) {
		return nil, fmt.Errorf("an instance can't go inside its own component")
	}
	e.Begin("Insert instance")
	defer e.Commit()
	inst := &model.Node{Type: model.TypeInstance, Name: comp.Name, X: x, Y: y, W: comp.W, H: comp.H,
		ComponentID: comp.ID, SourceID: comp.ID, LayoutChild: comp.LayoutChild}
	inst.LayoutChild.Absolute = false
	// Insert synchronizes new instances after assigning IDs.
	return e.Insert(parent, -1, inst)
}

// Detach turns instances into plain frames.
func (e *Editor) Detach(ids ...string) {
	e.Do("Detach instance", func() {
		for _, id := range ids {
			inst := e.Doc.Node(id)
			if inst == nil || inst.Type != model.TypeInstance {
				continue
			}
			e.touch(inst)
			inst.Type = model.TypeFrame
			inst.ComponentID, inst.SourceID, inst.Overrides, inst.PropValues = "", "", nil, nil
			for _, c := range inst.Children {
				model.Walk(c, func(n *model.Node) bool {
					e.touch(n)
					n.SourceID, n.Overrides, n.PropRefs = "", nil, nil
					return n.Type != model.TypeInstance
				})
			}
		}
	})
}

// ResetOverrides drops an instance's local changes.
func (e *Editor) ResetOverrides(id string) {
	inst := e.Doc.Node(id)
	if inst == nil || inst.Type != model.TypeInstance {
		return
	}
	e.Do("Reset instance", func() {
		e.touch(inst)
		inst.Overrides = nil
		for _, c := range inst.Children {
			model.Walk(c, func(n *model.Node) bool {
				e.touch(n)
				n.Overrides = nil
				return true
			})
		}
		e.syncInstance(inst)
	})
}
