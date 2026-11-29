package editor

import (
	"designtool/internal/model"
)

// txn is an open transaction: the state before its first change to
// each thing it touched.
type txn struct {
	label  string
	before state
	depth  int
	dirty  map[*model.Node]bool // nodes whose subtree needs layout and syncing
	vars   bool                 // variables changed: re-apply every binding
}

// Begin opens a transaction; nested Begin calls join the outer one.
// Every Begin needs a Commit.
func (e *Editor) Begin(label string) {
	if e.tx != nil {
		e.tx.depth++
		return
	}
	e.tx = &txn{label: label, before: newState(), dirty: map[*model.Node]bool{}}
}

// Commit closes the transaction opened by the matching Begin. The
// outermost Commit runs the layout pass and records one undo step.
func (e *Editor) Commit() {
	if e.tx == nil {
		return
	}
	if e.tx.depth > 0 {
		e.tx.depth--
		return
	}
	e.Flush()
	t := e.tx
	e.tx = nil
	if len(t.before.nodes) == 0 && len(t.before.children) == 0 && len(t.before.pages) == 0 && t.before.meta == nil {
		e.applyQueued()
		return
	}
	after := e.captureAfter(t.before)
	e.history.push(step{label: t.label, before: t.before, after: after, page: e.PageID, sel: e.Selection()})
	e.Dirty = true
	c := e.changeTo(after, t.before, t.label)
	e.emit(c)
	if len(e.remote) > 0 {
		// Changes from others arrived during this gesture but come
		// first in the shared order: apply them, then this one again
		// on top, as everyone else will.
		e.applyQueued()
		_ = e.ApplyRemote(c)
	}
	e.notify()
}

// Do runs fn inside its own transaction.
func (e *Editor) Do(label string, fn func()) {
	e.Begin(label)
	defer e.Commit()
	fn()
}

// InTransaction reports whether a transaction is open.
func (e *Editor) InTransaction() bool { return e.tx != nil }

func (e *Editor) mustTx() *txn {
	if e.tx == nil {
		// A change outside Begin/Commit still gets recorded: open an
		// implicit transaction that the next Flush-on-idle commits.
		e.Begin("Edit")
	}
	return e.tx
}

// touch records n's fields before a change and marks it for layout.
func (e *Editor) touch(n *model.Node) {
	t := e.mustTx()
	if _, ok := t.before.nodes[n]; !ok {
		t.before.nodes[n] = n.CloneShallow()
	}
	t.dirty[n] = true
}

// touchKids records a container's child list before a change.
func (e *Editor) touchKids(c any) {
	t := e.mustTx()
	if _, ok := t.before.children[c]; !ok {
		t.before.children[c] = append([]*model.Node(nil), children(c)...)
	}
	if n, ok := c.(*model.Node); ok {
		e.touch(n)
	}
}

// touchCreated records that n (and its subtree) didn't exist before.
func (e *Editor) touchCreated(n *model.Node) {
	t := e.mustTx()
	model.Walk(n, func(c *model.Node) bool {
		if _, ok := t.before.nodes[c]; !ok {
			t.before.nodes[c] = nil
		}
		t.dirty[c] = true
		return true
	})
}

// touchPage records a page's fields before a change.
func (e *Editor) touchPage(p *model.Page) {
	t := e.mustTx()
	if _, ok := t.before.pages[p]; !ok {
		t.before.pages[p] = *p
	}
}

// touchMeta records the document-level lists before a change.
func (e *Editor) touchMeta() {
	t := e.mustTx()
	if t.before.meta == nil {
		t.before.meta = captureMeta(e.Doc)
	}
}

// captureAfter copies the current state of everything before touched.
func (e *Editor) captureAfter(before state) state {
	after := newState()
	for live, saved := range before.nodes {
		if e.Doc.Node(live.ID) == live {
			after.nodes[live] = live.CloneShallow()
		} else if saved != nil {
			after.nodes[live] = nil
		}
	}
	for c := range before.children {
		after.children[c] = append([]*model.Node(nil), children(c)...)
	}
	for p := range before.pages {
		after.pages[p] = *p
	}
	if before.meta != nil {
		after.meta = captureMeta(e.Doc)
	}
	return after
}
