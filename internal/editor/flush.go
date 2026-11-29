package editor

import (
	"designtool/internal/autolayout"
	"designtool/internal/model"
)

// Flush brings the document up to date with the open transaction's
// changes, without committing it: bound variables are applied,
// instances follow their components, auto layout and groups are laid
// out and revisions advance so renderers redraw. Commit calls it; long
// gestures call it after every move.
func (e *Editor) Flush() {
	t := e.tx
	if t == nil {
		return
	}
	if t.vars {
		e.applyAllBindings()
		t.vars = false
	} else {
		for n := range t.dirty {
			if len(n.Bindings) > 0 && e.Doc.Node(n.ID) == n {
				e.applyBindings(n)
			}
		}
	}
	e.syncDirtyComponents(t)

	pass := autolayout.Pass{Measure: e.Measurer, Before: e.touch}
	roots := map[*model.Node]bool{}
	for n := range t.dirty {
		if e.Doc.Node(n.ID) != n {
			continue
		}
		r := n
		for r.Parent() != nil {
			r = r.Parent()
		}
		roots[r] = true
	}
	for r := range roots {
		pass.Run(r)
	}
	if len(t.dirty) > 0 {
		e.routeConnectors()
	}

	rev := e.Doc.Bump()
	for n := range t.before.nodes {
		if e.Doc.Node(n.ID) == n {
			n.Touch(rev)
		}
	}
	for r := range roots {
		if p := e.Doc.PageOf(r.ID); p != nil {
			p.Touch(rev)
		}
	}
	for p := range t.before.pages {
		p.Touch(rev)
	}
	for c := range t.before.children {
		if p, ok := c.(*model.Page); ok {
			p.Touch(rev)
		}
	}
	t.dirty = map[*model.Node]bool{}
}

// Relayout lays out every layer of the document again, after the text
// measurer changed (fonts loaded).
func (e *Editor) Relayout() {
	e.Do("Layout", func() {
		for _, p := range e.Doc.Pages {
			for _, n := range p.Children {
				e.tx.dirty[n] = true
			}
		}
	})
}
