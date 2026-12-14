package editor

import (
	"fmt"
	"maps"

	"designtool/internal/model"
)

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
