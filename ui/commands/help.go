package commands

func (r *Registry) helpCommands() {
	g := "Help"
	r.add(&Command{ID: "help.shortcuts", Label: "Keyboard shortcuts", Group: g, Shortcut: "Mod+/", Run: r.h.ShowShortcuts})
	r.add(&Command{ID: "help.settings", Label: "Settings", Group: g, Run: r.h.ShowSettings})
	r.add(&Command{ID: "help.about", Label: "About Design Tool", Group: g, Icon: "sparkle", Run: r.h.ShowAbout})
}
