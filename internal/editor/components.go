package editor

import (
	"encoding/json"
	"fmt"
	"maps"
	"sort"

	"designtool/internal/model"
)

// rootFields are the component properties its instances inherit on the
// instance layer itself; position and size stay the instance's own.
var rootFields = []string{"fills", "strokes", "stroke", "cornerRadius", "cornerRadii", "effects",
	"clipContent", "layout", "layoutGrids", "opacity", "blendMode"}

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
	if _, err := e.Insert(parent, -1, inst); err != nil {
		return nil, err
	}
	e.syncInstance(inst)
	return inst, nil
}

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

// applyProps writes the instance's property values into the layers that
// reference them.
func (e *Editor) applyProps(inst *model.Node) {
	comp := e.Doc.Node(inst.ComponentID)
	values := map[string]string{}
	if comp != nil {
		for _, d := range comp.ComponentDefs {
			values[d.Name] = d.Default
		}
	}
	maps.Copy(values, inst.PropValues)
	for _, c := range inst.Children {
		model.Walk(c, func(n *model.Node) bool {
			for field, prop := range n.PropRefs {
				v, ok := values[prop]
				if !ok {
					continue
				}
				switch field {
				case "characters":
					if n.Text != nil && !n.IsOverridden("text") {
						n.Text.Characters = v
					}
				case "visible":
					n.Hidden = v == "false"
				case "component":
					if n.Type == model.TypeInstance && v != "" && v != n.ComponentID && e.Doc.Node(v) != nil {
						n.ComponentID = v
						e.syncInstance(n)
					}
				}
			}
			return true
		})
	}
}

// copyFields copies the JSON fields keys from src into dst, skipping
// the fields in skip.
func copyFields(dst, src *model.Node, keys, skip []string) {
	sm := nodeMap(src)
	dm := nodeMap(dst)
	skipSet := map[string]bool{}
	for _, s := range skip {
		skipSet[s] = true
	}
	for _, k := range keys {
		if skipSet[k] {
			continue
		}
		if v, ok := sm[k]; ok {
			dm[k] = v
		} else {
			delete(dm, k)
		}
	}
	b, err := json.Marshal(dm)
	if err != nil {
		return
	}
	var next model.Node
	if json.Unmarshal(b, &next) != nil {
		return
	}
	kids, parent := dst.Children, dst.Parent()
	*dst = next
	dst.Children = kids
	dst.SetParent(parent)
}

func nodeMap(n *model.Node) map[string]any {
	b, _ := json.Marshal(n.CloneShallow())
	m := map[string]any{}
	_ = json.Unmarshal(b, &m)
	return m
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

// SetInstanceProp sets a component property value on an instance.
func (e *Editor) SetInstanceProp(id, name, value string) {
	inst := e.Doc.Node(id)
	if inst == nil || inst.Type != model.TypeInstance {
		return
	}
	e.Do("Instance property", func() {
		e.touch(inst)
		if inst.PropValues == nil {
			inst.PropValues = map[string]string{}
		}
		inst.PropValues[name] = value
		e.syncInstance(inst)
	})
}

// AddComponentProp declares a property on a component and links field
// ("characters", "visible" or "component") of layer target to it.
func (e *Editor) AddComponentProp(compID string, def model.ComponentPropDef, targetID, field string) error {
	comp := e.Doc.Node(compID)
	if comp == nil || comp.Type != model.TypeComponent {
		return fmt.Errorf("component %q not found", compID)
	}
	e.Begin("Component property")
	defer e.Commit()
	e.touch(comp)
	comp.ComponentDefs = append(comp.ComponentDefs, def)
	if t := e.Doc.Node(targetID); t != nil && targetID != "" {
		e.touch(t)
		if t.PropRefs == nil {
			t.PropRefs = map[string]string{}
		}
		t.PropRefs[field] = def.Name
	}
	return nil
}

// CombineAsVariants puts the selected components in a component set,
// naming each variant.
func (e *Editor) CombineAsVariants() (*model.Node, error) {
	sel := e.TopLevelSelection()
	for _, n := range sel {
		if n.Type != model.TypeComponent {
			return nil, fmt.Errorf("select only components to combine")
		}
	}
	if len(sel) < 2 {
		return nil, fmt.Errorf("select two or more components")
	}
	e.Begin("Combine as variants")
	defer e.Commit()
	for i, n := range sel {
		if len(n.VariantProps) == 0 {
			e.touch(n)
			n.VariantProps = map[string]string{"Variant": fmt.Sprintf("%d", i+1)}
			if i == 0 {
				n.VariantProps["Variant"] = "Default"
			}
		}
	}
	set, err := e.Group(true)
	if err != nil {
		return nil, err
	}
	e.touch(set)
	set.Type = model.TypeComponentSet
	def := NewNode(model.TypeComponentSet)
	set.Strokes, set.Stroke, set.CornerRadius = def.Strokes, def.Stroke, def.CornerRadius
	set.Name = sel[0].Name
	set.Layout = &model.AutoLayout{Mode: model.LayoutHorizontal, Gap: 24, Padding: model.UniformPadding(24), Wrap: true}
	set.LayoutChild.SizingH, set.LayoutChild.SizingV = model.SizingHug, model.SizingHug
	return set, nil
}

// SetVariant switches an instance to the variant with prop = value.
func (e *Editor) SetVariant(instID, prop, value string) error {
	inst := e.Doc.Node(instID)
	if inst == nil || inst.Type != model.TypeInstance {
		return fmt.Errorf("instance %q not found", instID)
	}
	comp := e.Doc.Node(inst.ComponentID)
	if comp == nil || comp.Parent() == nil || comp.Parent().Type != model.TypeComponentSet {
		return fmt.Errorf("instance has no variants")
	}
	want := maps.Clone(comp.VariantProps)
	want[prop] = value
	for _, v := range comp.Parent().Children {
		if v.Type == model.TypeComponent && maps.Equal(v.VariantProps, want) {
			e.Do("Switch variant", func() {
				e.touch(inst)
				inst.ComponentID = v.ID
				e.syncInstance(inst)
			})
			return nil
		}
	}
	return fmt.Errorf("no variant with %s=%s", prop, value)
}

// VariantOptions lists the variant properties of an instance's
// component set and the values each takes.
func (e *Editor) VariantOptions(instID string) map[string][]string {
	inst := e.Doc.Node(instID)
	if inst == nil {
		return nil
	}
	comp := e.Doc.Node(inst.ComponentID)
	if comp == nil || comp.Parent() == nil || comp.Parent().Type != model.TypeComponentSet {
		return nil
	}
	out := map[string][]string{}
	seen := map[string]bool{}
	for _, v := range comp.Parent().Children {
		for k, val := range v.VariantProps {
			if !seen[k+"="+val] {
				seen[k+"="+val] = true
				out[k] = append(out[k], val)
			}
		}
	}
	for k := range out {
		sort.Strings(out[k])
	}
	return out
}
