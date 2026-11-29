package editor

// step is one undoable change.
type step struct {
	label         string
	before, after state
	page          string
	sel           []string
}

// history holds the undo and redo stacks.
type history struct {
	undo, redo []step
	limit      int
}

func (h *history) push(s step) {
	h.undo = append(h.undo, s)
	if h.limit > 0 && len(h.undo) > h.limit {
		h.undo = h.undo[len(h.undo)-h.limit:]
	}
	h.redo = nil
}

// CanUndo reports whether there is a change to undo, and its label.
func (e *Editor) CanUndo() (bool, string) {
	if len(e.history.undo) == 0 {
		return false, ""
	}
	return true, e.history.undo[len(e.history.undo)-1].label
}

// CanRedo reports whether there is a change to redo, and its label.
func (e *Editor) CanRedo() (bool, string) {
	if len(e.history.redo) == 0 {
		return false, ""
	}
	return true, e.history.redo[len(e.history.redo)-1].label
}

// Undo reverts the last change.
func (e *Editor) Undo() bool {
	e.Commit()
	if len(e.history.undo) == 0 {
		return false
	}
	s := e.history.undo[len(e.history.undo)-1]
	e.history.undo = e.history.undo[:len(e.history.undo)-1]
	e.history.redo = append(e.history.redo, s)
	e.restore(s.before, s.after, s, "Undo "+s.label)
	return true
}

// Redo re-applies the last undone change.
func (e *Editor) Redo() bool {
	e.Commit()
	if len(e.history.redo) == 0 {
		return false
	}
	s := e.history.redo[len(e.history.redo)-1]
	e.history.redo = e.history.redo[:len(e.history.redo)-1]
	e.history.undo = append(e.history.undo, s)
	e.restore(s.after, s.before, s, "Redo "+s.label)
	return true
}

func (e *Editor) restore(st, other state, s step, label string) {
	st.apply(e.Doc)
	e.Doc.Reindex()
	rev := e.Doc.Bump()
	for n := range st.nodes {
		if e.Doc.Node(n.ID) == n {
			n.Touch(rev)
		}
	}
	for _, p := range e.Doc.Pages {
		p.Touch(rev)
	}
	if e.Doc.Page(s.page) != nil {
		e.PageID = s.page
	}
	e.selection = e.selection[:0]
	for _, id := range s.sel {
		if e.Doc.Node(id) != nil {
			e.selection = append(e.selection, id)
		}
	}
	e.Dirty = true
	e.emit(e.changeTo(st, other, label))
	e.notify()
}
