package commands

func (r *Registry) fileCommands() {
	h := r.h
	g := "File"
	r.add(&Command{ID: "file.new", Label: "New file", Group: g, Shortcut: "Mod+N", Icon: "page", Run: h.NewDocument})
	r.add(&Command{ID: "file.open", Label: "Open…", Group: g, Shortcut: "Mod+O", Icon: "folder", Run: h.Open})
	r.add(&Command{ID: "file.save", Label: "Save", Group: g, Shortcut: "Mod+S", Icon: "save", Run: func() { h.Save(false) }})
	r.add(&Command{ID: "file.saveAs", Label: "Save as…", Group: g, Shortcut: "Mod+Shift+S", Run: func() { h.Save(true) }})
	r.add(&Command{ID: "file.import", Label: "Import (SVG, image, Figma, Sketch)…", Group: g, Shortcut: "Mod+Shift+I", Icon: "upload", Run: h.Import})
	r.add(&Command{ID: "file.share", Label: "Share and collaborate…", Group: g, Shortcut: "Mod+Alt+S", Icon: "share", Run: h.ShowShare})
	r.add(&Command{ID: "file.saveVersion", Label: "Save version", Group: g, Shortcut: "Mod+Alt+Shift+S", Icon: "history",
		Run: func() { _, err := r.s.Editor.SaveVersion(""); r.s.Error(err) }})
	r.add(&Command{ID: "file.versions", Label: "Version history…", Group: g, Icon: "history", Run: h.ShowVersions})
	r.add(&Command{ID: "file.export", Label: "Export…", Group: g, Shortcut: "Mod+Shift+E", Icon: "export", Run: h.Export})
}
