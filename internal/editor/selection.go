package editor

import (
	"slices"

	"designtool/internal/model"
)

// Selection returns the selected layer IDs in selection order.
func (e *Editor) Selection() []string {
	return append([]string(nil), e.selection...)
}

// SelectionCount returns the size without copying the IDs.
func (e *Editor) SelectionCount() int { return len(e.selection) }

// FirstSelectedID returns the first selected layer ID, or "" for an empty selection.
func (e *Editor) FirstSelectedID() string {
	if len(e.selection) == 0 {
		return ""
	}
	return e.selection[0]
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
	if e.selected != nil {
		return e.selected[id]
	}
	return slices.Contains(e.selection, id)
}

// Select replaces the selection. Layers on another page switch to it.
func (e *Editor) Select(ids ...string) {
	e.setSelection(ids, true)
	e.notify()
}

// Use a linear scan for small selections. At larger sizes an index
// avoids checking every ID against every other ID during a marquee.
const selectionIndexThreshold = 32

func (e *Editor) setSelection(ids []string, switchPage bool) {
	if cap(e.selection) > 4*max(selectionIndexThreshold, len(ids)) {
		e.selection, e.selected = nil, nil
	}
	clear(e.selection)
	e.selection = slices.Grow(e.selection[:0], len(ids))
	switch {
	case len(ids) < selectionIndexThreshold:
		e.selected = nil
	case e.selected == nil:
		e.selected = make(map[string]bool, len(ids))
	default:
		clear(e.selected)
	}
	for _, id := range ids {
		page := e.Doc.PageOf(id)
		if page == nil || e.IsSelected(id) {
			continue
		}
		if switchPage {
			e.PageID = page.ID
		}
		e.selection = append(e.selection, id)
		if e.selected != nil {
			e.selected[id] = true
		}
	}
}

// ToggleSelected adds id to the selection or removes it.
func (e *Editor) ToggleSelected(id string) {
	if e.IsSelected(id) {
		i := slices.Index(e.selection, id)
		e.selection = slices.Delete(e.selection, i, i+1)
		delete(e.selected, id)
		e.notify()
		return
	}
	e.Select(append(e.Selection(), id)...)
}

// SelectAll selects the top-level layers of the page, or the siblings of
// the current selection.
func (e *Editor) SelectAll() {
	list := e.Page().Children
	for _, id := range e.selection {
		if n := e.Doc.Node(id); n != nil {
			if n.Parent() != nil {
				list = n.Parent().Children
			}
			break
		}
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
	e.selection = slices.DeleteFunc(e.selection, func(id string) bool {
		if e.Doc.Node(id) != nil {
			return false
		}
		delete(e.selected, id)
		return true
	})
}

// TopLevelSelection returns the selected layers without those inside
// another selected layer.
func (e *Editor) TopLevelSelection() []*model.Node {
	out := make([]*model.Node, 0, len(e.selection))
layers:
	for _, id := range e.selection {
		n := e.Doc.Node(id)
		if n == nil {
			continue
		}
		for parent := n.Parent(); parent != nil; parent = parent.Parent() {
			if e.IsSelected(parent.ID) {
				continue layers
			}
		}
		out = append(out, n)
	}
	return out
}
