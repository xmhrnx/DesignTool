package editor

import "designtool/internal/model"

// Selection returns the selected layer IDs in selection order.
func (e *Editor) Selection() []string {
	return append([]string(nil), e.selection...)
}

// SelectedNodes returns the selected layers that still exist.
func (e *Editor) SelectedNodes() []*model.Node {
	out := make([]*model.Node, 0, len(e.selection))
	for _, id := range e.selection {
		if n := e.Doc.Node(id); n != nil {
			out = append(out, n)
		}
	}
	return out
}

// IsSelected reports whether id is selected.
func (e *Editor) IsSelected(id string) bool {
	for _, s := range e.selection {
		if s == id {
			return true
		}
	}
	return false
}

// Select replaces the selection. Layers on another page switch to it.
func (e *Editor) Select(ids ...string) {
	e.selection = e.selection[:0]
	for _, id := range ids {
		if n := e.Doc.Node(id); n != nil && !e.IsSelected(id) {
			if p := e.Doc.PageOf(id); p != nil && p.ID != e.PageID {
				e.PageID = p.ID
			}
			e.selection = append(e.selection, id)
		}
	}
	e.notify()
}

// ToggleSelected adds id to the selection or removes it.
func (e *Editor) ToggleSelected(id string) {
	if e.IsSelected(id) {
		out := e.selection[:0]
		for _, s := range e.selection {
			if s != id {
				out = append(out, s)
			}
		}
		e.selection = out
		e.notify()
		return
	}
	e.Select(append(e.Selection(), id)...)
}

// SelectAll selects the top-level layers of the page, or the siblings of
// the current selection.
func (e *Editor) SelectAll() {
	list := e.Page().Children
	if sel := e.SelectedNodes(); len(sel) > 0 && sel[0].Parent() != nil {
		list = sel[0].Parent().Children
	}
	ids := make([]string, 0, len(list))
	for _, n := range list {
		if !n.Hidden && !n.Locked {
			ids = append(ids, n.ID)
		}
	}
	e.Select(ids...)
}

// pruneSelection drops IDs that no longer exist.
func (e *Editor) pruneSelection() {
	out := e.selection[:0]
	for _, id := range e.selection {
		if e.Doc.Node(id) != nil {
			out = append(out, id)
		}
	}
	e.selection = out
}

// TopLevelSelection returns the selected layers without those inside
// another selected layer.
func (e *Editor) TopLevelSelection() []*model.Node {
	sel := e.SelectedNodes()
	out := sel[:0:0]
	for _, n := range sel {
		inside := false
		for _, o := range sel {
			if o != n && model.IsAncestor(o, n) {
				inside = true
				break
			}
		}
		if !inside {
			out = append(out, n)
		}
	}
	return out
}
