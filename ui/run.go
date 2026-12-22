// Package ui is the desktop app: window setup and the root view.
package ui

import (
	"bytes"
	"designtool/internal/selfupdate"
	"image"
	_ "image/png" // the app icon
	"os"

	"github.com/xmhrnx/giode/v2"

	"designtool/assets"
	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/internal/prefs"
	"designtool/ui/session"
	"designtool/ui/theme"
)

// Options say what the window starts with.
type Options struct {
	File  string // a file to open
	Join  string // a session address to join
	Token string // the session's token
	Name  string // the user's name in sessions
}

// Run opens the app window and blocks until it closes.
func Run(o Options) error {
	giode.UseGofont()
	if err := giode.RegisterIconsFS(assets.Icons, "icons"); err != nil {
		return err
	}
	theme.Install()
	switch prefs.Theme() {
	case prefs.ThemeDark:
		theme.ApplyMode(true)
	case prefs.ThemeLight:
		theme.ApplyMode(false)
	default:
		if dark, err := giode.SystemDarkMode(); err == nil {
			theme.ApplyMode(dark)
		}
	}
	logo, _, err := image.Decode(bytes.NewReader(assets.AppIcon))
	if err != nil {
		return err
	}
	ed := editor.New(model.NewDocument("Untitled"))
	name := o.Name
	if name == "" {
		name = prefs.Name()
	}
	ed.SetMe(model.Author{Name: name, Kind: model.AuthorHuman})
	s := session.New(ed)
	addr := ""
	if mcpEnabled() {
		addr = mcpAddr()
	}
	var root *root
	app := giode.New(giode.Config{
		OnFileDrop: func(paths []string) { root.dropFiles(paths) },
		// The system's own frame, colored like the app. On macOS the
		// content runs under the transparent title bar, beside the
		// traffic lights; elsewhere the top bar sits under the title bar.
		NativeFrame: giode.NativeFrame{
			Appearance:           giode.FrameAppearanceTheme,
			TitleBar:             "theme.chrome",
			TitleText:            "theme.text",
			Border:               "theme.border",
			Corners:              giode.FrameCornersRound,
			ContentUnderTitleBar: true,
		},
		OnSystemThemeChange: func(dark bool) {
			if prefs.Theme() == prefs.ThemeSystem {
				theme.ApplyMode(dark)
			}
		},
		Title:      "Design Tool",
		Size:       image.Pt(1440, 900),
		MinSize:    image.Pt(900, 560),
		Resizable:  true,
		Background: "theme.background",
		Icon:       assets.AppIcon,
		MCP:        mcpEnabled(),
		MCPOptions: giode.MCPOptions{Addr: mcpAddr()},
	})
	s.App = app
	root = newRoot(s, logo, addr)
	switch {
	case o.Join != "":
		root.share.JoinNow(o.Join, o.Token)
	case o.File != "":
		root.openPath(o.File)
	default:
		root.offerRestore()
	}
	root.startAutosave()
	root.installTools()
	defer selfupdate.Config().Start().Stop()
	return app.Run(root.view)
}

// mcpEnabled is on unless DESIGNTOOL_MCP=0.
func mcpEnabled() bool { return os.Getenv("DESIGNTOOL_MCP") != "0" }

func mcpAddr() string {
	if a := os.Getenv("DESIGNTOOL_MCP_ADDR"); a != "" {
		return a
	}
	return "127.0.0.1:7600"
}
