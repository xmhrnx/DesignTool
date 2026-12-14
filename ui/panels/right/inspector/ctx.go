// Package inspector is the Design tab of the right panel: one section
// per group of properties of the selected layers.
package inspector

import (
	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/ui/session"
)

// ctx reads and writes the selection for the sections.
type ctx struct {
	s *session.Session
}

func (c ctx) ed() *editor.Editor { return c.s.Editor }

// nodes returns the selected layers.
func (c ctx) nodes() []*model.Node { return c.s.Editor.SelectedNodes() }

// first returns the first selected layer, or nil.
func (c ctx) first() *model.Node {
	if n := c.nodes(); len(n) > 0 {
		return n[0]
	}
	return nil
}

// num reads a number from every selected layer; ok is false when they
// differ or nothing is selected.
func (c ctx) num(fn func(*model.Node) float64) (float64, bool) {
	ns := c.nodes()
	if len(ns) == 0 {
		return 0, false
	}
	v := fn(ns[0])
	for _, n := range ns[1:] {
		if fn(n) != v {
			return v, false
		}
	}
	return v, true
}

// str reads a string from every selected layer.
func (c ctx) str(fn func(*model.Node) string) string {
	ns := c.nodes()
	if len(ns) == 0 {
		return ""
	}
	v := fn(ns[0])
	for _, n := range ns[1:] {
		if fn(n) != v {
			return ""
		}
	}
	return v
}

// all changes every selected layer in one undo step.
func (c ctx) all(label string, fn func(*model.Node), props ...string) {
	c.s.Editor.UpdateSelection(label, fn, props...)
}

// one changes the first selected layer.
func (c ctx) one(label string, fn func(*model.Node), props ...string) {
	if n := c.first(); n != nil {
		c.s.Editor.Update(n.ID, fn, props...)
	}
}
