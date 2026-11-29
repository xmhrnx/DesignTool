package editor

import (
	"fmt"

	"designtool/internal/model"
)

// CreateCollection adds a variable collection with the named modes
// ("Light", "Dark"); with no names it gets one mode, "Default".
func (e *Editor) CreateCollection(name string, modes ...string) *model.VariableCollection {
	e.Begin("Create collection")
	defer e.Commit()
	e.touchMeta()
	if len(modes) == 0 {
		modes = []string{"Default"}
	}
	c := &model.VariableCollection{ID: e.Doc.NewID("collection"), Name: name}
	for _, m := range modes {
		c.Modes = append(c.Modes, model.VariableMode{ID: e.Doc.NewID("mode"), Name: m})
	}
	c.DefaultMode = c.Modes[0].ID
	e.Doc.Collections = append(e.Doc.Collections, c)
	return c
}

// AddMode adds a mode to a collection, copying the default mode's values.
func (e *Editor) AddMode(collID, name string) (*model.VariableMode, error) {
	c := e.Doc.Collection(collID)
	if c == nil {
		return nil, fmt.Errorf("collection %q not found", collID)
	}
	e.Begin("Add mode")
	defer e.Commit()
	e.touchMeta()
	c = e.Doc.Collection(collID)
	m := model.VariableMode{ID: e.Doc.NewID("mode"), Name: name}
	c.Modes = append(c.Modes, m)
	for _, v := range e.Doc.Variables {
		if v.CollectionID == c.ID {
			v.Values[m.ID] = v.Values[c.DefaultMode]
		}
	}
	e.tx.vars = true
	return &m, nil
}

// ModeID finds a mode of a collection by ID or name.
func ModeID(c *model.VariableCollection, idOrName string) string {
	for _, m := range c.Modes {
		if m.ID == idOrName || m.Name == idOrName {
			return m.ID
		}
	}
	return ""
}

// CreateVariable adds a variable to a collection. Values are given per
// mode ID or name as strings; modes left out get the first value given.
func (e *Editor) CreateVariable(collID, name string, t model.VarType, values map[string]string) (*model.Variable, error) {
	c := e.Doc.Collection(collID)
	if c == nil {
		return nil, fmt.Errorf("collection %q not found", collID)
	}
	if e.Doc.Variable(name) != nil {
		return nil, fmt.Errorf("a variable named %q exists", name)
	}
	v := &model.Variable{CollectionID: c.ID, Name: name, Type: t, Values: map[string]model.Value{}}
	var first *model.Value
	for k, s := range values {
		mid := ModeID(c, k)
		if mid == "" {
			return nil, fmt.Errorf("collection %q has no mode %q", c.Name, k)
		}
		val, err := model.ParseValue(t, s)
		if err != nil {
			return nil, fmt.Errorf("value for %s: %w", k, err)
		}
		v.Values[mid] = val
		if first == nil || mid == c.DefaultMode {
			first = &val
		}
	}
	for _, m := range c.Modes {
		if _, ok := v.Values[m.ID]; !ok && first != nil {
			v.Values[m.ID] = *first
		}
	}
	e.Begin("Create variable")
	defer e.Commit()
	e.touchMeta()
	v.ID = e.Doc.NewID("var")
	e.Doc.Variables = append(e.Doc.Variables, v)
	return v, nil
}

// SetVariableValue sets a variable's value in one mode (ID or name).
func (e *Editor) SetVariableValue(varID, mode, value string) error {
	v := e.Doc.Variable(varID)
	if v == nil {
		return fmt.Errorf("variable %q not found", varID)
	}
	c := e.Doc.Collection(v.CollectionID)
	mid := ModeID(c, mode)
	if mid == "" {
		return fmt.Errorf("mode %q not found", mode)
	}
	val, err := model.ParseValue(v.Type, value)
	if err != nil {
		return err
	}
	e.Begin("Set variable")
	defer e.Commit()
	e.touchMeta()
	e.Doc.Variable(v.ID).Values[mid] = val
	e.tx.vars = true
	return nil
}

// RenameVariable renames a variable.
func (e *Editor) RenameVariable(varID, name string) {
	if e.Doc.Variable(varID) == nil || name == "" {
		return
	}
	e.Do("Rename variable", func() {
		e.touchMeta()
		e.Doc.Variable(varID).Name = name
	})
}

// DeleteVariable removes a variable and unbinds it everywhere.
func (e *Editor) DeleteVariable(varID string) {
	v := e.Doc.Variable(varID)
	if v == nil {
		return
	}
	e.Begin("Delete variable")
	defer e.Commit()
	e.touchMeta()
	for i, x := range e.Doc.Variables {
		if x.ID == v.ID {
			e.Doc.Variables = append(e.Doc.Variables[:i:i], e.Doc.Variables[i+1:]...)
			break
		}
	}
	for _, p := range e.Doc.Pages {
		model.WalkAll(p.Children, func(n *model.Node) bool {
			for k, id := range n.Bindings {
				if id == v.ID {
					e.touch(n)
					delete(n.Bindings, k)
				}
			}
			return true
		})
	}
}

// Bind links a layer property (model.Bind*) to a variable.
func (e *Editor) Bind(nodeID, prop, varID string) error {
	n := e.Doc.Node(nodeID)
	if n == nil {
		return fmt.Errorf("layer %q not found", nodeID)
	}
	v := e.Doc.Variable(varID)
	if v == nil {
		return fmt.Errorf("variable %q not found", varID)
	}
	if want := propType(prop); want == "" {
		return fmt.Errorf("property %q can't be bound; use one of %v", prop, model.BindableProps)
	} else if want != v.Type {
		return fmt.Errorf("property %q needs a %s variable, %q is %s", prop, want, v.Name, v.Type)
	}
	e.Update(nodeID, func(n *model.Node) {
		if n.Bindings == nil {
			n.Bindings = map[string]string{}
		}
		n.Bindings[prop] = v.ID
	}, "bindings")
	return nil
}

// Unbind removes a binding, keeping the current value.
func (e *Editor) Unbind(nodeID, prop string) {
	e.Update(nodeID, func(n *model.Node) { delete(n.Bindings, prop) }, "bindings")
}

// SetNodeMode picks the mode of a collection for a layer's subtree.
func (e *Editor) SetNodeMode(nodeID, collID, mode string) error {
	c := e.Doc.Collection(collID)
	if c == nil {
		return fmt.Errorf("collection %q not found", collID)
	}
	mid := ModeID(c, mode)
	if mid == "" && mode != "" {
		return fmt.Errorf("mode %q not found", mode)
	}
	e.Begin("Set mode")
	defer e.Commit()
	e.Update(nodeID, func(n *model.Node) {
		if mid == "" {
			delete(n.VariableModes, c.ID)
			return
		}
		if n.VariableModes == nil {
			n.VariableModes = map[string]string{}
		}
		n.VariableModes[c.ID] = mid
	}, "variableModes")
	e.tx.vars = true
	return nil
}

func propType(prop string) model.VarType {
	switch prop {
	case model.BindFill, model.BindStroke:
		return model.VarColor
	case model.BindText:
		return model.VarString
	case model.BindVisible:
		return model.VarBoolean
	case model.BindRadius, model.BindGap, model.BindPadding, model.BindOpacity, model.BindWidth,
		model.BindHeight, model.BindFontSize, model.BindStrokeWeight:
		return model.VarNumber
	}
	return ""
}
