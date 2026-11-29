package agent

import "designtool/internal/editor"

func (t *tools) historyTools() {
	add(t, "undo", "Undoes the last change.", func(e *editor.Editor, _ struct{}) (any, error) {
		_, label := e.CanUndo()
		if !e.Undo() {
			return "nothing to undo", nil
		}
		return "undid " + label, nil
	})
	add(t, "redo", "Redoes the last undone change.", func(e *editor.Editor, _ struct{}) (any, error) {
		_, label := e.CanRedo()
		if !e.Redo() {
			return "nothing to redo", nil
		}
		return "redid " + label, nil
	})
}
