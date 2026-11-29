package agent

import (
	"designtool/internal/editor"
	"designtool/internal/model"
)

type instanceArgs struct {
	Component string            `json:"component" description:"component ID or name"`
	Parent    string            `json:"parent,omitempty"`
	X         float64           `json:"x,omitempty"`
	Y         float64           `json:"y,omitempty"`
	Props     map[string]string `json:"props,omitempty"`
}

type propArgs struct {
	Component string `json:"component"`
	Name      string `json:"name"`
	Type      string `json:"type" enum:"TEXT,BOOLEAN,INSTANCE_SWAP"`
	Default   string `json:"default,omitempty"`
	Target    string `json:"target,omitempty" description:"layer inside the component the property drives"`
	Field     string `json:"field,omitempty" enum:"characters,visible,component"`
}

type instancePropArgs struct {
	Instance string `json:"instance"`
	Name     string `json:"name"`
	Value    string `json:"value"`
}

type variantArgs struct {
	Instance string `json:"instance"`
	Property string `json:"property"`
	Value    string `json:"value"`
}

func (t *tools) componentTools() {
	add(t, "create_component", "Turns layers into a main component (a single frame converts in place).",
		func(e *editor.Editor, in idsArgs) (any, error) {
			e.Select(in.IDs...)
			c, err := e.CreateComponent()
			if err != nil {
				return nil, err
			}
			return map[string]string{"id": c.ID, "name": c.Name}, nil
		})
	add(t, "create_instance", "Places an instance of a component; instances follow later changes to the component.",
		func(e *editor.Editor, in instanceArgs) (any, error) {
			id := in.Component
			if c := findComponent(e, in.Component); c != nil {
				id = c.ID
			}
			parent, err := container(e, in.Parent)
			if err != nil {
				return nil, err
			}
			n, err := e.CreateInstance(id, parent, in.X, in.Y)
			if err != nil {
				return nil, err
			}
			for k, v := range in.Props {
				e.SetInstanceProp(n.ID, k, v)
			}
			return map[string]string{"id": n.ID}, nil
		})
	add(t, "detach_instance", "Turns instances into plain frames.", func(e *editor.Editor, in idsArgs) (any, error) {
		e.Detach(in.IDs...)
		return "detached", nil
	})
	add(t, "reset_instance", "Drops an instance's overrides.", func(e *editor.Editor, in nodeArgs) (any, error) {
		e.ResetOverrides(in.ID)
		return "reset", nil
	})
	add(t, "add_component_property", "Declares a text, boolean or instance-swap property on a component and links it to a layer field.",
		func(e *editor.Editor, in propArgs) (any, error) {
			def := model.ComponentPropDef{Name: in.Name, Type: model.PropType(in.Type), Default: in.Default}
			return "added", e.AddComponentProp(in.Component, def, in.Target, in.Field)
		})
	add(t, "set_instance_property", "Sets a component property value on an instance.", func(e *editor.Editor, in instancePropArgs) (any, error) {
		e.SetInstanceProp(in.Instance, in.Name, in.Value)
		return "set", nil
	})
	add(t, "combine_as_variants", "Combines components into a component set; each becomes a variant.",
		func(e *editor.Editor, in idsArgs) (any, error) {
			e.Select(in.IDs...)
			s, err := e.CombineAsVariants()
			if err != nil {
				return nil, err
			}
			return map[string]string{"id": s.ID}, nil
		})
	add(t, "set_variant", "Switches an instance to another variant.", func(e *editor.Editor, in variantArgs) (any, error) {
		return "switched", e.SetVariant(in.Instance, in.Property, in.Value)
	})
	add(t, "list_components", "Lists main components with their properties and variants.", func(e *editor.Editor, _ struct{}) (any, error) {
		type comp struct {
			ID      string                   `json:"id"`
			Name    string                   `json:"name"`
			Props   []model.ComponentPropDef `json:"props,omitempty"`
			Variant map[string]string        `json:"variant,omitempty"`
			Width   float64                  `json:"width"`
			Height  float64                  `json:"height"`
			Uses    int                      `json:"instances"`
		}
		var out []comp
		for _, c := range e.Doc.Components() {
			out = append(out, comp{c.ID, c.Name, c.ComponentDefs, c.VariantProps, c.W, c.H, len(e.Doc.Instances(c.ID))})
		}
		return out, nil
	})
}

func findComponent(e *editor.Editor, s string) *model.Node {
	for _, c := range e.Doc.Components() {
		if c.ID == s || c.Name == s {
			return c
		}
	}
	return nil
}
