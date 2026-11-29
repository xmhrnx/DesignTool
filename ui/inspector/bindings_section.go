package inspector

import (
	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/widgets"
)

// bindingsSection binds layer properties to variables and picks the
// variable mode of frames.
type bindingsSection struct {
	c ctx
}

// bindable lists the properties offered per variable type.
var bindable = []struct {
	prop  string
	label string
	typ   model.VarType
}{
	{model.BindFill, "Fill", model.VarColor},
	{model.BindStroke, "Stroke", model.VarColor},
	{model.BindRadius, "Radius", model.VarNumber},
	{model.BindGap, "Gap", model.VarNumber},
	{model.BindPadding, "Padding", model.VarNumber},
	{model.BindOpacity, "Opacity", model.VarNumber},
	{model.BindFontSize, "Font size", model.VarNumber},
	{model.BindText, "Text", model.VarString},
	{model.BindVisible, "Visible", model.VarBoolean},
}

func newBindingsSection(c ctx) *bindingsSection { return &bindingsSection{c: c} }

// options lists the variables of type t, "" first for no binding.
func (b *bindingsSection) options(t model.VarType) (labels, values []string) {
	labels, values = []string{"—"}, []string{""}
	for _, v := range b.c.ed().Doc.Variables {
		if v.Type == t {
			labels = append(labels, v.Name)
			values = append(values, v.ID)
		}
	}
	return labels, values
}

func (b *bindingsSection) field(prop string, t model.VarType) *widgets.SelectField {
	labels, values := b.options(t)
	key := prop + "|" + joinIDs(values)
	return giode.Keyed("binding", key, func() *widgets.SelectField {
		return widgets.NewSelectField(labels, values, func() string {
			if n := b.c.first(); n != nil {
				return n.Bindings[prop]
			}
			return ""
		}, func(v string) {
			for _, n := range b.c.nodes() {
				if v == "" {
					b.c.ed().Unbind(n.ID, prop)
				} else {
					b.c.s.Error(b.c.ed().Bind(n.ID, prop, v))
				}
			}
		})
	})
}

func (b *bindingsSection) modeField(col *model.VariableCollection) *widgets.SelectField {
	labels, values := []string{"Default"}, []string{""}
	for _, m := range col.Modes {
		labels = append(labels, m.Name)
		values = append(values, m.ID)
	}
	return giode.Keyed("mode-pick", col.ID+"|"+joinIDs(values), func() *widgets.SelectField {
		return widgets.NewSelectField(labels, values, func() string {
			if n := b.c.first(); n != nil {
				return n.VariableModes[col.ID]
			}
			return ""
		}, func(v string) {
			for _, n := range b.c.nodes() {
				b.c.s.Error(b.c.ed().SetNodeMode(n.ID, col.ID, v))
			}
		})
	})
}

func (b *bindingsSection) view() giode.Element {
	n := b.c.first()
	d := b.c.ed().Doc
	if n == nil || len(d.Variables) == 0 {
		return nil
	}
	var rows []giode.Element
	for _, bd := range bindable {
		if bd.prop == model.BindText || bd.prop == model.BindFontSize {
			if n.Text == nil {
				continue
			}
		}
		if (bd.prop == model.BindGap || bd.prop == model.BindPadding) && !n.HasAutoLayout() {
			continue
		}
		if has(d, bd.typ) {
			rows = append(rows, widgets.Labeled(bd.label, b.field(bd.prop, bd.typ)))
		}
	}
	if n.Type.IsFrameLike() {
		for _, col := range d.Collections {
			if len(col.Modes) > 1 {
				rows = append(rows, widgets.Labeled(col.Name+" mode", b.modeField(col)))
			}
		}
	}
	return widgets.Section("Variables", nil, rows...)
}

func has(d *model.Document, t model.VarType) bool {
	for _, v := range d.Variables {
		if v.Type == t {
			return true
		}
	}
	return false
}

func joinIDs(ids []string) string {
	s := ""
	for _, id := range ids {
		s += id + ","
	}
	return s
}
