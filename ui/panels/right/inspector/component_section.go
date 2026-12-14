package inspector

import (
	"maps"
	"slices"
	"strconv"

	"github.com/xmhrnx/giode/v2"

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
	if comp == nil || comp.Type != model.TypeComponent {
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
		if n.Type == model.TypeText && n.Text != nil && n.PropRefs["characters"] == "" {
			name := n.Name
			for i := 2; used[name]; i++ {
				name = n.Name + " " + strconv.Itoa(i)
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
	if comp == nil || comp.Type != model.TypeComponent {
		return
	}
	e := s.c.ed()
	e.Begin("Add variant")
	defer e.Commit()
	props := nextVariant(comp)
	e.Select(comp.ID)
	ids := e.Duplicate(comp.W+24, 0)
	if len(ids) == 0 {
		return
	}
	copyID := ids[0]
	e.Update(copyID, func(n *model.Node) {
		n.Type = model.TypeComponent
		n.Name = comp.Name
		n.VariantProps = props
	})
	if p := comp.Parent(); p != nil && p.Type == model.TypeComponentSet {
		return
	}
	e.Select(comp.ID, copyID)
	_, err := e.CombineAsVariants()
	s.c.s.Error(err)
}

// nextVariant changes one axis and keeps the other properties so the
// new variant is selectable from the original instance.
func nextVariant(comp *model.Node) map[string]string {
	props := maps.Clone(comp.VariantProps)
	if props == nil {
		props = make(map[string]string)
	}
	axis := "Variant"
	if _, ok := props[axis]; !ok && len(props) > 0 {
		axis = slices.Sorted(maps.Keys(props))[0]
	}
	used := map[string]bool{props[axis]: true}
	if set := comp.Parent(); set != nil && set.Type == model.TypeComponentSet {
		for _, child := range set.Children {
			used[child.VariantProps[axis]] = true
		}
	}
	for i := 2; ; i++ {
		value := "Variant " + strconv.Itoa(i)
		if !used[value] {
			props[axis] = value
			return props
		}
	}
}

func (s *componentSection) propertyRows(n *model.Node) []giode.Element {
	rows := make([]giode.Element, len(n.ComponentDefs))
	for i, def := range n.ComponentDefs {
		rows[i] = s.propertyRow(def)
	}
	return rows
}
