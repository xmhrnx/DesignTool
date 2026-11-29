package inspector

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// componentSection shows a main component's description and lets text
// layers inside it become text properties.
type componentSection struct {
	c       ctx
	desc    *widgets.TextField
	expose  *widgets.TextButton
	variant *widgets.TextButton
}

func newComponentSection(c ctx) *componentSection {
	s := &componentSection{c: c}
	s.desc = widgets.NewTextField("Description", func() string {
		if n := c.first(); n != nil {
			return n.Description
		}
		return ""
	}, func(v string) { c.one("Description", func(n *model.Node) { n.Description = v }, "description") })
	s.expose = widgets.NewTextButton("Make texts into properties", "text", false, s.exposeTexts)
	s.variant = widgets.NewTextButton("Add variant", "plus", false, s.addVariant)
	return s
}

// exposeTexts declares a text property for every text layer inside the
// component that isn't linked yet.
func (s *componentSection) exposeTexts() {
	comp := s.c.first()
	if comp == nil {
		return
	}
	e := s.c.ed()
	e.Begin("Text properties")
	defer e.Commit()
	used := map[string]bool{}
	for _, d := range comp.ComponentDefs {
		used[d.Name] = true
	}
	model.Walk(comp, func(n *model.Node) bool {
		if n.Type == model.TypeText && n.PropRefs["characters"] == "" {
			name := n.Name
			for i := 2; used[name]; i++ {
				name = n.Name + " " + string(rune('0'+i))
			}
			used[name] = true
			s.c.s.Error(e.AddComponentProp(comp.ID, model.ComponentPropDef{Name: name, Type: model.PropText, Default: n.Text.Characters}, n.ID, "characters"))
		}
		return n == comp || n.Type != model.TypeInstance
	})
}

// addVariant duplicates the component into a set, or adds a variant to
// the set it is in.
func (s *componentSection) addVariant() {
	comp := s.c.first()
	if comp == nil {
		return
	}
	e := s.c.ed()
	e.Begin("Add variant")
	defer e.Commit()
	ids := e.Duplicate(comp.W+24, 0)
	if len(ids) == 0 {
		return
	}
	copyID := ids[0]
	e.Update(copyID, func(n *model.Node) {
		n.Type = model.TypeComponent
		n.Name = comp.Name
		n.VariantProps = map[string]string{"Variant": "Variant 2"}
	})
	if p := comp.Parent(); p != nil && p.Type == model.TypeComponentSet {
		return
	}
	e.Select(comp.ID, copyID)
	_, err := e.CombineAsVariants()
	s.c.s.Error(err)
}

func (s *componentSection) view() giode.Element {
	n := s.c.first()
	if n == nil || n.Type != model.TypeComponent {
		return nil
	}
	var rows []giode.Element
	for _, d := range n.ComponentDefs {
		rows = append(rows, giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter},
			giode.Icon("text", giode.Styles{Width: 12, Height: 12, Color: "theme.muted"}),
			giode.Text(d.Name+" · "+d.Default, giode.Styles{Color: "theme.text", FontSize: 12})))
	}
	rows = append(rows, s.desc, giode.Row(giode.Styles{Gap: 6}, s.expose, s.variant))
	return widgets.Section("Component", nil, rows...)
}
