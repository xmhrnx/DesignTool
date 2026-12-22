package commands

func (r *Registry) editCommands() {
	e, h, s := r.s.Editor, r.h, r.s
	g := "Edit"
	r.add(&Command{ID: "edit.undo", Label: "Undo", Group: g, Shortcut: "Mod+Z", Icon: "undo",
		Run: func() { e.Undo() }, Enabled: func() bool { ok, _ := e.CanUndo(); return ok }})
	r.add(&Command{ID: "edit.redo", Label: "Redo", Group: g, Shortcut: "Mod+Shift+Z", Icon: "redo",
		Run: func() { e.Redo() }, Enabled: func() bool { ok, _ := e.CanRedo(); return ok }})
	r.add(&Command{ID: "edit.redoY", Label: "Redo", Group: "hidden", Shortcut: "Mod+Y", Run: func() { e.Redo() }})
	r.add(&Command{ID: "edit.copy", Label: "Copy", Group: g, Shortcut: "Mod+C", Icon: "copy", Enabled: r.hasSelection,
		Run: func() {
			data, err := e.Copy()
			s.Error(err)
			h.CopyToSystem(data)
		}})
	r.add(&Command{ID: "edit.cut", Label: "Cut", Group: g, Shortcut: "Mod+X", Enabled: r.hasSelection,
		Run: func() {
			data, err := e.Cut()
			s.Error(err)
			h.CopyToSystem(data)
		}})
	r.add(&Command{ID: "edit.paste", Label: "Paste", Group: g, Shortcut: "Mod+V", Run: h.PasteFromSystem})
	r.styleCommands()
	r.add(&Command{ID: "edit.duplicate", Label: "Duplicate", Group: g, Shortcut: "Mod+D", Enabled: r.hasSelection,
		Run: func() { e.Duplicate(10, 10) }})
	del := func() {
		if s.Canvas.EditingPath() {
			s.Canvas.DeletePathPoint()
			return
		}
		e.Delete(e.Selection()...)
	}
	r.add(&Command{ID: "edit.delete", Label: "Delete", Group: g, Shortcut: "Delete", Icon: "trash", Enabled: r.hasSelection, Run: del})
	r.add(&Command{ID: "edit.backspace", Label: "Delete", Group: "hidden", Shortcut: "Backspace", Enabled: r.hasSelection, Run: del})
	r.add(&Command{ID: "edit.path", Label: "Edit points", Group: g, Shortcut: "Enter", Icon: "pen", Enabled: r.hasSelection,
		Run: func() { s.Canvas.EditPath() }})
	r.add(&Command{ID: "edit.flatten", Label: "Flatten to vector", Group: g, Shortcut: "Mod+E", Enabled: r.hasSelection,
		Run: func() { e.Flatten(e.Selection()...) }})
	r.add(&Command{ID: "edit.selectAll", Label: "Select all", Group: g, Shortcut: "Mod+A", Run: e.SelectAll})
	r.add(&Command{ID: "edit.deselect", Label: "Deselect / leave", Group: g, Shortcut: "Esc", Run: s.Canvas.Escape})
	r.add(&Command{ID: "edit.findLayers", Label: "Find layers…", Group: g, Shortcut: "Mod+F", Icon: "search", Run: h.FindLayers})
	r.add(&Command{ID: "edit.palette", Label: "Command palette…", Group: g, Shortcut: "Mod+K", Icon: "search", Run: h.ShowPalette})
	r.add(&Command{ID: "edit.variables", Label: "Variables…", Group: g, Shortcut: "Mod+Alt+V", Icon: "variable", Run: h.ShowVariables})
	nudge := func(id, label, key string, dx, dy float64) {
		r.add(&Command{ID: id, Label: label, Group: "hidden", Shortcut: key, Enabled: r.hasSelection,
			Run: func() { e.MoveBy(e.Selection(), dx, dy) }})
	}
	nudge("nudge.left", "Nudge left", "Left", -1, 0)
	nudge("nudge.right", "Nudge right", "Right", 1, 0)
	nudge("nudge.up", "Nudge up", "Up", 0, -1)
	nudge("nudge.down", "Nudge down", "Down", 0, 1)
	nudge("nudge.left10", "Nudge left 10", "Shift+Left", -10, 0)
	nudge("nudge.right10", "Nudge right 10", "Shift+Right", 10, 0)
	nudge("nudge.up10", "Nudge up 10", "Shift+Up", 0, -10)
	nudge("nudge.down10", "Nudge down 10", "Shift+Down", 0, 10)
}
