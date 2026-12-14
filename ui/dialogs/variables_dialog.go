package dialogs

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"designtool/internal/model"
	"designtool/ui/session"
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
	d.close = newCloseButton(func() { d.open = false })
	d.newColl = newCollectionButton(func() {
		c := e.CreateCollection(fmt.Sprintf("Collection %d", len(e.Doc.Collections)+1), "Light", "Dark")
		d.coll = c.ID
	})
	d.newMode = addModeButton(func() {
		if c := d.collection(); c != nil {
			_, err := e.AddMode(c.ID, fmt.Sprintf("Mode %d", len(c.Modes)+1))
			s.Error(err)
		}
	})
	d.varName = newVariableNameField()
	d.varType = variableTypeField(func() string { return d.typ }, func(v string) { d.typ = v })
	d.newVar = addVariableButton(d.addVariable)
	d.varName.Submit(func(string) { d.addVariable() })
	d.scroll = newDialogScroll(d.table)
	d.dialog = newDialog(&d.open, d.content)
	return d
}

// Show opens the dialog.
func (d *Variables) Show() { d.open = true }

// collection is the collection being edited, or nil when none exists.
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
	if len(c.Modes) == 0 {
		d.s.Notify("Add a mode to this collection first.")
		return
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

// collectionTabs keeps a button for each collection.
func (d *Variables) collectionTabs() []giode.Element {
	var kids []giode.Element
	for _, c := range d.s.Editor.Doc.Collections {
		id := c.ID
		kids = append(kids, giode.Keyed("var-coll", id, func() *giode.PressableElement {
			return dialogChoice("Collection", func(s giode.PressState) giode.Element {
				col := d.s.Editor.Doc.Collection(id)
				if col == nil {
					return d.collectionLabel("transparent", "")
				}
				bg := "transparent"
				if d.coll == id {
					bg = "theme.active"
				} else if s.Hovered {
					bg = "theme.hover"
				}
				return d.collectionLabel(bg, col.Name)
			}, func(giode.ClickEvent) { d.coll = id })
		}))
	}
	return kids
}

// valueField edits one variable's value in one mode.
func (d *Variables) valueField(v *model.Variable, mode string) giode.Element {
	id := v.ID
	return giode.Keyed("var-value", id+"|"+mode, func() *widgets.TextField {
		return variableCell("value", func() string {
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
		return variableCell("name", func() string {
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
		return d.tableEmpty()
	}
	cols := "180 70"
	var cells []giode.Element
	for _, m := range c.Modes {
		cols += " 1fr"
		cells = append(cells, d.columnLabel(m.Name))
	}
	for _, v := range d.s.Editor.Doc.Variables {
		if v.CollectionID != c.ID {
			continue
		}
		cells = append(cells, d.nameField(v), d.columnLabel(typeLabel(v.Type)))
		for _, m := range c.Modes {
			cells = append(cells, d.valueField(v, m.ID))
		}
	}
	return d.tableGrid(cols, cells)
}

func typeLabel(t model.VarType) string {
	for i, v := range varTypeValues {
		if v == string(t) {
			return varTypeLabels[i]
		}
	}
	return string(t)
}

// Layout draws the dialog while open.
func (d *Variables) Layout(gtx giode.Context) giode.Dimensions { return d.dialog.Layout(gtx) }
