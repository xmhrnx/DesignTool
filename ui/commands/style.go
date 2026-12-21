package commands

func (r *Registry) styleCommands() {
	e := r.s.Editor
	r.add(&Command{ID: "edit.copyStyle", Label: "Copy style", Group: "Edit", Shortcut: "Mod+Shift+C",
		Enabled: e.CanCopyStyle, Run: func() {
			e.CopyStyle()
			r.s.Notify("Style copied")
		}})
	r.add(&Command{ID: "edit.pasteStyle", Label: "Paste style", Group: "Edit", Shortcut: "Mod+Shift+V",
		Enabled: e.CanPasteStyle, Run: e.PasteStyle})
}
