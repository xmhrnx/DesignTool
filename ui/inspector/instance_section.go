package inspector

import (
	"sort"

	"github.com/xmhrnx/giode"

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
		return giode.Keyed("iprop-bool", id+"|"+def.Name, func() *widgets.SelectField {
			return widgets.NewSelectField([]string{"Shown", "Hidden"}, []string{"true", "false"}, value,
				func(v string) { s.c.ed().SetInstanceProp(id, def.Name, v) })
		})
	}
	return giode.Keyed("iprop-text", id+"|"+def.Name, func() *widgets.TextField {
		return widgets.NewTextField(def.Name, value, func(v string) { s.c.ed().SetInstanceProp(id, def.Name, v) })
	})
}

func (s *instanceSection) view() giode.Element {
	n := s.c.first()
	if n == nil || n.Type != model.TypeInstance {
		return nil
	}
	comp := s.c.ed().Node(n.ComponentID)
	name := "Missing component"
	if comp != nil {
		name = comp.Name
	}
	rows := []giode.Element{giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
		giode.Icon("component", giode.Styles{Width: 14, Height: 14, Color: "#8b4dff"}),
		giode.Text(name, giode.Styles{Color: "#8b4dff", FontSize: 12, FontWeight: giode.FontWeightMedium}))}
	opts := s.c.ed().VariantOptions(n.ID)
	keys := make([]string, 0, len(opts))
	for k := range opts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		rows = append(rows, widgets.Labeled(k, s.variant(n, k, opts[k])))
	}
	if comp != nil {
		for _, d := range comp.ComponentDefs {
			rows = append(rows, widgets.Labeled(d.Name, s.prop(n, d)))
		}
	}
	return widgets.Section("Instance", []giode.Element{s.main, s.reset, s.detach}, rows...)
}
