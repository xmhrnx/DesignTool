package commands

import (
	"designtool/internal/editor"
	"designtool/internal/model"
)

// toggleLock locks the selection, or unlocks it when all are locked.
func toggleLock(e *editor.Editor) {
	all := true
	for _, n := range e.SelectedNodes() {
		all = all && n.Locked
	}
	e.UpdateSelection("Lock", func(n *model.Node) { n.Locked = !all }, "locked")
}

// toggleHide hides the selection, or shows it when all are hidden.
func toggleHide(e *editor.Editor) {
	all := true
	for _, n := range e.SelectedNodes() {
		all = all && n.Hidden
	}
	e.UpdateSelection("Hide", func(n *model.Node) { n.Hidden = !all }, "hidden")
}
