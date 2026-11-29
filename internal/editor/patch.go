package editor

import (
	"encoding/json"
	"fmt"

	"designtool/internal/model"
)

// Patch is a partial layer update in the node JSON form: keys are the
// JSON field names of model.Node ("x", "fills", "text", "layout", ...).
// Nested objects replace the whole field.
type Patch map[string]any

// immutable are fields a patch may not change.
var immutable = map[string]bool{"id": true, "type": true, "children": true}

// ApplyPatch merges p into layer id inside a transaction. On an instance
// child the changed fields are recorded as overrides, so they survive
// changes to the main component.
func (e *Editor) ApplyPatch(id string, p Patch) error {
	n := e.Doc.Node(id)
	if n == nil {
		return fmt.Errorf("layer %q not found", id)
	}
	for k := range p {
		if immutable[k] {
			return fmt.Errorf("field %q can't be patched", k)
		}
	}
	cur, err := json.Marshal(n.CloneShallow())
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(cur, &m); err != nil {
		return err
	}
	for k, v := range p {
		if v == nil {
			delete(m, k)
		} else {
			m[k] = v
		}
	}
	merged, err := json.Marshal(m)
	if err != nil {
		return err
	}
	var next model.Node
	if err := json.Unmarshal(merged, &next); err != nil {
		return fmt.Errorf("patch %s: %w", id, err)
	}
	e.Begin("Edit " + n.Name)
	defer e.Commit()
	oldW, oldH := n.W, n.H
	e.touch(n)
	kids, parent := n.Children, n.Parent()
	*n = next
	n.Children = kids
	n.SetParent(parent)
	for k := range p {
		n.MarkOverride(k)
	}
	if n.W != oldW || n.H != oldH {
		e.constrainChildren(n, oldW, oldH)
	}
	return nil
}

// Update changes layer id with fn inside a transaction; props names the
// fields fn changes, for instance overrides.
func (e *Editor) Update(id string, fn func(n *model.Node), props ...string) {
	n := e.Doc.Node(id)
	if n == nil {
		return
	}
	e.Begin("Edit " + n.Name)
	defer e.Commit()
	e.touch(n)
	oldW, oldH := n.W, n.H
	fn(n)
	for _, p := range props {
		n.MarkOverride(p)
	}
	if n.W != oldW || n.H != oldH {
		e.constrainChildren(n, oldW, oldH)
	}
}

// UpdateSelection runs fn on every selected layer in one transaction.
func (e *Editor) UpdateSelection(label string, fn func(n *model.Node), props ...string) {
	e.Do(label, func() {
		for _, n := range e.SelectedNodes() {
			e.Update(n.ID, fn, props...)
		}
	})
}
