package shell

import (
	"image"

	"github.com/xmhrnx/giode"

	"designtool/ui/commands"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// TopBar holds the logo, menus, tools, document name and view controls.
type TopBar struct {
	s      *session.Session
	menus  *MenuBar
	tools  *ToolStrip
	name   *widgets.TextField
	theme  *widgets.IconButton
	zoom   *ZoomMenu
	export *widgets.TextButton
	share  *widgets.TextButton
	ai     giode.Element
	logo   image.Image
}

// NewTopBar builds the bar once.
func NewTopBar(s *session.Session, reg *commands.Registry, mcpAddr string, logo image.Image) *TopBar {
	t := &TopBar{s: s, logo: logo, menus: NewMenuBar(reg), tools: NewToolStrip(reg), zoom: NewZoomMenu(s, reg)}
	t.name = widgets.NewTextField("Untitled", func() string { return s.Editor.Doc.Name }, func(v string) {
		s.Editor.RenameDocument(v)
	})
	t.name.Input().Styles(giode.Styles{FontSize: theme.FontTitle, FontWeight: giode.FontWeightSemiBold, Color: "theme.text",
		Background: "transparent", BorderColor: "transparent", Padding: giode.SymmetricInset(6, 4), Width: 130, TextAlign: giode.TextAlignEnd})
	t.theme = widgets.NewIconButton("moon", "Dark mode  "+giode.FormatShortcut("Mod+Shift+D"), func() { reg.Exec("view.theme") })
	t.export = widgets.NewTextButton("Export", "export", false, func() { reg.Exec("file.export") })
	t.share = widgets.NewTextButton("Share", "share", true, func() { reg.Exec("file.share") })
	t.ai = aiBadge(mcpAddr)
	return t
}

// aiBadge shows where AI agents connect.
func aiBadge(addr string) giode.Element {
	if addr == "" {
		return giode.Box(giode.Styles{})
	}
	chip := giode.Row(giode.Styles{Gap: 5, Align: giode.AlignCenter, Padding: giode.SymmetricInset(8, 4), BorderRadius: 12,
		Background: "theme.field"},
		giode.Box(giode.Styles{Width: 7, Height: 7, BorderRadius: 4, Background: "theme.success"}),
		giode.Text("MCP", giode.Styles{Color: "theme.muted", FontSize: theme.FontSmall, FontWeight: giode.FontWeightMedium}))
	return giode.Tooltip(chip, "AI agents can edit this file over MCP at http://"+addr+"/mcp")
}

// Layout draws the bar.
func (t *TopBar) Layout(gtx giode.Context) giode.Dimensions {
	if theme.Dark() {
		t.theme.SetIcon("sun")
	} else {
		t.theme.SetIcon("moon")
	}
	left := giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		giode.IconImage(t.logo, giode.Styles{Width: 24, Height: 24}), t.menus)
	right := giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Justify: giode.JustifyEnd},
		t.name, dirtyDot(t.s.Editor.Dirty), peopleStack(t.s), t.ai, t.theme, t.zoom, t.export, t.share)
	return giode.Stack(giode.Styles{Width: -1},
		giode.Row(giode.Styles{Width: -1, Height: theme.TopBarHeight, Padding: giode.SymmetricInset(10, 0), Align: giode.AlignCenter,
			Background: "theme.chrome", Wrap: giode.WrapNoWrap},
			left,
			giode.Box(giode.Styles{FlexGrow: 1, Width: -1, Justify: giode.JustifyCenter}, t.tools),
			right,
		),
		giode.Divider(giode.Styles{Color: "theme.border"}),
	).Layout(gtx)
}

// dirtyDot marks unsaved changes.
func dirtyDot(dirty bool) giode.Element {
	if !dirty {
		return giode.Box(giode.Styles{Width: 6})
	}
	return giode.Tooltip(giode.Box(giode.Styles{Width: 6, Height: 6, BorderRadius: 3, Background: "theme.muted"}), "Unsaved changes")
}
