package inspector

import (
	"maps"
	"slices"

	"github.com/xmhrnx/giode/v2"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// instanceSection shows an instance's component, variant pickers and
// property values, with detach, reset and go-to-main actions.
type instanceSection struct {
	c                   ctx
	main, detach, reset *widgets.IconButton
}

func newInstanceSection(c ctx) *instanceSection {
	s := &instanceSection{c: c}
	s.main = widgets.NewIconButton("target", "Go to main component", func() {
		if n := c.first(); n != nil && n.ComponentID != "" {
			c.ed().Select(n.ComponentID)
			c.s.Canvas.ZoomToSelection()
		}
	}).Size(24)
	s.detach = widgets.NewIconButton("unlock", "Detach instance", func() { c.ed().Detach(c.ed().Selection()...) }).Size(24)
	s.reset = widgets.NewIconButton("undo", "Reset overrides", func() {
		if n := c.first(); n != nil {
			c.ed().ResetOverrides(n.ID)
		}
	}).Size(24)
	return s
}

func (s *instanceSection) variant(inst *model.Node, prop string, options []string) giode.Element {
	return giode.Keyed("variant", inst.ID+"|"+prop+"|"+joinIDs(options), func() *widgets.SelectField {
		return widgets.NewSelectField(options, options, func() string {
			n := s.c.ed().Node(inst.ID)
			if n == nil {
				return ""
			}
			if comp := s.c.ed().Node(n.ComponentID); comp != nil {
				return comp.VariantProps[prop]
			}
			return ""
		}, func(v string) { s.c.s.Error(s.c.ed().SetVariant(inst.ID, prop, v)) })
	})
}

func (s *instanceSection) prop(inst *model.Node, def model.ComponentPropDef) giode.Element {
	id := inst.ID
	value := func() string {
		n := s.c.ed().Node(id)
		if n == nil {
			return def.Default
		}
		if v, ok := n.PropValues[def.Name]; ok {
			return v
		}
		return def.Default
	}
	if def.Type == model.PropBoolean {
		return giode.Keyed("iprop-bool", [4]string{id, inst.ComponentID, def.Name, def.Default}, func() *widgets.SelectField {
			return widgets.NewSelectField([]string{"Shown", "Hidden"}, []string{"true", "false"}, value,
				func(v string) { s.c.ed().SetInstanceProp(id, def.Name, v) })
		})
	}
	return giode.Keyed("iprop-text", [4]string{id, inst.ComponentID, def.Name, def.Default}, func() *widgets.TextField {
		return widgets.NewTextField(def.Name, value, func(v string) { s.c.ed().SetInstanceProp(id, def.Name, v) })
	})
}

func (s *instanceSection) controls(n *model.Node) giode.Element {
	comp := s.c.ed().Node(n.ComponentID)
	name := "Missing component"
	if comp != nil {
		name = comp.Name
	}
	var rows []giode.Element
	opts := s.c.ed().VariantOptions(n.ID)
	for _, k := range slices.Sorted(maps.Keys(opts)) {
		rows = append(rows, s.variantRow(k, n, opts[k]))
	}
	if comp != nil {
		for _, d := range comp.ComponentDefs {
			rows = append(rows, s.propertyRow(d, n))
		}
	}
	return s.view(name, rows)
}
