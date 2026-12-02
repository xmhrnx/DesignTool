package dialogs

import (
	"fmt"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/input"
	"github.com/xmhrnx/giode/ui/components/scroll"
	"github.com/xmhrnx/giode/ui/styles/properties"

	"designtool/internal/model"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// Variables manages variable collections, their modes and values.
type Variables struct {
	s       *session.Session
	open    bool
	dialog  *giode.DialogElement
	close   *widgets.IconButton
	scroll  *scroll.Scroll
	coll    string
	newColl *widgets.TextButton
	newMode *widgets.TextButton
	newVar  *widgets.TextButton
	varName *input.Input
	varType *widgets.SelectField
	typ     string
}

var (
	varTypeLabels = []string{"Color", "Number", "String", "Boolean"}
	varTypeValues = []string{string(model.VarColor), string(model.VarNumber), string(model.VarString), string(model.VarBoolean)}
	varDefaults   = map[string]string{string(model.VarColor): "#5546ff", string(model.VarNumber): "8", string(model.VarString): "Text", string(model.VarBoolean): "true"}
)

// NewVariables builds the dialog once.
func NewVariables(s *session.Session) *Variables {
	d := &Variables{s: s, typ: string(model.VarColor)}
	e := s.Editor
	d.close = widgets.NewIconButton("close", "Close", func() { d.open = false }).Size(26)
	d.newColl = widgets.NewTextButton("New collection", "plus", false, func() {
		c := e.CreateCollection(fmt.Sprintf("Collection %d", len(e.Doc.Collections)+1), "Light", "Dark")
		d.coll = c.ID
	})
	d.newMode = widgets.NewTextButton("Add mode", "plus", false, func() {
		if c := d.collection(); c != nil {
			_, err := e.AddMode(c.ID, fmt.Sprintf("Mode %d", len(c.Modes)+1))
			s.Error(err)
		}
	})
	d.varName = giode.Input.Text("New variable name, e.g. color/primary", theme.Field).Label("Variable name")
	d.varType = widgets.NewSelectField(varTypeLabels, varTypeValues, func() string { return d.typ }, func(v string) { d.typ = v })
	d.newVar = widgets.NewTextButton("Add variable", "plus", true, d.addVariable)
	d.varName.Submit(func(string) { d.addVariable() })
	d.scroll = giode.Scroll(d.table, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}})
	d.dialog = giode.Dialog(&d.open, d.content, panelStyles)
	return d
}

// Show opens the dialog.
func (d *Variables) Show() { d.open = true }

// collection is the collection being edited, creating one if none.
func (d *Variables) collection() *model.VariableCollection {
	doc := d.s.Editor.Doc
	if c := doc.Collection(d.coll); c != nil {
		return c
	}
	if len(doc.Collections) > 0 {
		d.coll = doc.Collections[0].ID
		return doc.Collections[0]
	}
	return nil
}

func (d *Variables) addVariable() {
	e := d.s.Editor
	c := d.collection()
	if c == nil {
		c = e.CreateCollection("Tokens", "Light", "Dark")
		d.coll = c.ID
	}
	name := d.varName.Text()
	if name == "" {
		name = fmt.Sprintf("variable-%d", len(e.Doc.Variables)+1)
	}
	_, err := e.CreateVariable(c.ID, name, model.VarType(d.typ), map[string]string{c.Modes[0].ID: varDefaults[d.typ]})
	if err != nil {
		d.s.Error(err)
		return
	}
	d.varName.SetText("")
}

// tabs lets the user switch collections.
func (d *Variables) tabs() giode.Element {
	var kids []giode.Element
	for _, c := range d.s.Editor.Doc.Collections {
		id := c.ID
		kids = append(kids, giode.Keyed("var-coll", id, func() *giode.PressableElement {
			return giode.Pressable(func(s giode.PressState) giode.Element {
				col := d.s.Editor.Doc.Collection(id)
				if col == nil {
					return giode.Box(giode.Styles{})
				}
				bg := "transparent"
				if d.coll == id {
					bg = "theme.active"
				} else if s.Hovered {
					bg = "theme.hover"
				}
				return giode.Box(giode.Styles{Padding: giode.SymmetricInset(10, 6), BorderRadius: 6, Background: bg},
					giode.Text(col.Name, theme.Body))
			}).Label("Collection").OnClick(func(giode.ClickEvent) { d.coll = id })
		}))
	}
	kids = append(kids, d.newColl, d.newMode)
	return giode.Row(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignCenter}, kids...)
}

// valueField edits one variable's value in one mode.
func (d *Variables) valueField(v *model.Variable, mode string) giode.Element {
	id := v.ID
	return giode.Keyed("var-value", id+"|"+mode, func() *widgets.TextField {
		return widgets.NewTextField("value", func() string {
			x := d.s.Editor.Doc.Variable(id)
			if x == nil {
				return ""
			}
			return x.Values[mode].StringForm()
		}, func(s string) { d.s.Error(d.s.Editor.SetVariableValue(id, mode, s)) })
	})
}

func (d *Variables) nameField(v *model.Variable) giode.Element {
	id := v.ID
	return giode.Keyed("var-name", id, func() *widgets.TextField {
		return widgets.NewTextField("name", func() string {
			if x := d.s.Editor.Doc.Variable(id); x != nil {
				return x.Name
			}
			return ""
		}, func(s string) { d.s.Editor.RenameVariable(id, s) })
	})
}

func (d *Variables) table() giode.Element {
	c := d.collection()
	if c == nil {
		return widgets.Empty("No variables yet. Add one below; a collection with Light and Dark modes is created for it.")
	}
	cols := "180 70"
	head := []giode.Element{giode.Text("Name", theme.Small), giode.Text("Type", theme.Small)}
	for _, m := range c.Modes {
		cols += " 1fr"
		head = append(head, giode.Text(m.Name, theme.Small))
	}
	cells := head
	for _, v := range d.s.Editor.Doc.Variables {
		if v.CollectionID != c.ID {
			continue
		}
		cells = append(cells, d.nameField(v), giode.Text(typeLabel(v.Type), theme.Small))
		for _, m := range c.Modes {
			cells = append(cells, d.valueField(v, m.ID))
		}
	}
	return giode.Grid(giode.Styles{GridColumns: properties.GridTracks(cols), Gap: 8, RowGap: 6, Width: -1, Align: giode.AlignCenter, Padding: giode.Inset{Right: 10}}, cells...)
}

func typeLabel(t model.VarType) string {
	for i, v := range varTypeValues {
		if v == string(t) {
			return varTypeLabels[i]
		}
	}
	return string(t)
}

func (d *Variables) content() giode.Element {
	return giode.Stack(giode.Styles{Width: 720, Height: 520, Gap: 12},
		header("Variables", d.close),
		note("Bind variables to fills, radii, gaps, text and more in the Design tab; switch a frame's mode to preview themes."),
		d.tabs(),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, d.scroll),
		giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, d.varName),
			giode.Box(giode.Styles{Width: 110}, d.varType),
			d.newVar),
	)
}

// Layout draws the dialog while open.
func (d *Variables) Layout(gtx giode.Context) giode.Dimensions { return d.dialog.Layout(gtx) }
