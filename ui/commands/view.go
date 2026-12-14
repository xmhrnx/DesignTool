package commands

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/internal/prefs"
	"designtool/ui/theme"
)

func (r *Registry) viewCommands() {
	c, h := r.s.Canvas, r.h
	g := "View"
	r.add(&Command{ID: "view.zoomIn", Label: "Zoom in", Group: g, Shortcut: "Mod+=", Icon: "zoom-in", Run: c.ZoomIn})
	r.add(&Command{ID: "view.zoomInPlus", Label: "Zoom in", Group: "hidden", Shortcut: "Mod+Shift+=", Run: c.ZoomIn})
	r.add(&Command{ID: "view.zoomOut", Label: "Zoom out", Group: g, Shortcut: "Mod+-", Run: c.ZoomOut})
	r.add(&Command{ID: "view.zoom100", Label: "Zoom to 100%", Group: g, Shortcut: "Mod+0", Run: func() { c.SetZoom(1) }})
	r.add(&Command{ID: "view.fit", Label: "Zoom to fit", Group: g, Shortcut: "Shift+1", Run: c.ZoomToFit})
	r.add(&Command{ID: "view.fitSelection", Label: "Zoom to selection", Group: g, Shortcut: "Shift+2", Enabled: r.hasSelection, Run: c.ZoomToSelection})
	r.add(&Command{ID: "view.rulers", Label: "Rulers", Group: g, Shortcut: "Shift+R", Run: c.ToggleRulers, Checked: c.Rulers})
	r.add(&Command{ID: "view.present", Label: "Present prototype", Group: g, Shortcut: "Mod+Alt+Enter", Icon: "play", Run: h.Present})
	r.add(&Command{ID: "view.outline", Label: "Outline mode", Group: g, Shortcut: "Mod+Alt+O", Run: c.ToggleOutline, Checked: c.Outline})
	fullKey := "F11"
	if giode.IsPlatform(giode.PlatformMacOS) {
		fullKey = "Mod+Ctrl+F"
	}
	r.add(&Command{ID: "view.fullscreen", Label: "Full screen", Group: g, Shortcut: fullKey,
		Run:     func() { r.s.App.SetFullscreen(!r.s.App.Fullscreen()) },
		Checked: func() bool { return r.s.App != nil && r.s.App.Fullscreen() }})
	r.add(&Command{ID: "view.minimap", Label: "Minimap", Group: g, Shortcut: "Shift+M", Run: c.ToggleMinimap, Checked: c.Minimap})
	r.add(&Command{ID: "view.guidesClear", Label: "Remove all guides", Group: g, Run: func() { r.s.Editor.SetGuides(nil) }})
	r.add(&Command{ID: "view.grids", Label: "Layout grids", Group: g, Shortcut: "Ctrl+G", Run: c.ToggleGrids, Checked: c.Grids})
	r.add(&Command{ID: "view.comments", Label: "Comment pins", Group: g, Shortcut: "Shift+C",
		Run:     func() { cm := c.Comments(); cm.Show = !cm.Show },
		Checked: func() bool { return c.Comments().Show }})
	r.add(&Command{ID: "view.commentsPanel", Label: "Comments panel", Group: g, Shortcut: "Mod+Alt+C", Icon: "comment", Run: h.ShowComments})
	r.add(&Command{ID: "view.left", Label: "Layers panel", Group: g, Shortcut: "Mod+\\", Run: h.ToggleLeftPanel})
	r.add(&Command{ID: "view.right", Label: "Inspector panel", Group: g, Shortcut: "Mod+Shift+\\", Run: h.ToggleRightPanel})
	r.add(&Command{ID: "view.theme", Label: "Dark mode", Group: g, Shortcut: "Mod+Shift+D", Icon: "moon",
		Run: func() {
			dark := giode.CurrentMode() != giode.ModeDark
			theme.ApplyMode(dark)
			r.s.Error(prefs.SetTheme(map[bool]string{true: prefs.ThemeDark, false: prefs.ThemeLight}[dark]))
		},
		Checked: func() bool { return giode.CurrentMode() == giode.ModeDark }})
	r.add(&Command{ID: "view.themeSystem", Label: "Match system theme", Group: g,
		Run: func() {
			r.s.Error(prefs.SetTheme(prefs.ThemeSystem))
			if dark, err := giode.SystemDarkMode(); err == nil {
				theme.ApplyMode(dark)
			}
		},
		Checked: func() bool { return prefs.Theme() == prefs.ThemeSystem }})
}
