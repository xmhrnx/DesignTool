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
	zoom   *ZoomMenu
	export *widgets.IconButton
	share  *widgets.TextButton
	ai     giode.Element
	logo   image.Image
	frame  *giode.TitleBarElement
}

// NewTopBar builds the bar once.
func NewTopBar(s *session.Session, reg *commands.Registry, mcpAddr string, logo image.Image) *TopBar {
	t := &TopBar{s: s, logo: logo, menus: NewMenuBar(reg), tools: NewToolStrip(reg), zoom: NewZoomMenu(s, reg)}
	t.name = widgets.NewTextField("Untitled", func() string { return s.Editor.Doc.Name }, func(v string) {
		s.Editor.RenameDocument(v)
	})
	t.name.Input().Styles(giode.Styles{FontSize: theme.FontTitle, FontWeight: giode.FontWeightSemiBold, Color: "theme.text",
		Background: "transparent", BorderColor: "transparent", Padding: giode.SymmetricInset(6, 4), Width: 120, TextAlign: giode.TextAlignEnd})
	t.export = widgets.NewIconButton("download", "Export  "+giode.FormatShortcut("Mod+Shift+E"), func() { reg.Exec("file.export") })
	t.share = widgets.NewTextButton("Share", "share", true, func() { reg.Exec("file.share") })

	t.ai = aiBadge(mcpAddr)
	t.frame = giode.TitleBar(s.App, "", giode.Styles{Background: "theme.chrome", Height: theme.TopBarHeight,
		BorderWidth: 1, BorderColor: "theme.border"}).
		Variant(frameVariant()).
		Icon(giode.IconImage(logo, giode.Styles{Width: 22, Height: 22})).
		Leading(t.leading()).
		Trailing(t.trailing())
	return t
}

// aiBadge shows where AI agents connect.
func aiBadge(addr string) giode.Element {
	if addr == "" {
		return giode.Box(giode.Styles{})
	}
	chip := giode.Row(giode.Styles{Gap: 4, Align: giode.AlignCenter, Padding: giode.SymmetricInset(6, 6), BorderRadius: 12},
		giode.Icon("robot", giode.Styles{Width: 15, Height: 15, Color: "theme.muted"}),
		giode.Box(giode.Styles{Width: 6, Height: 6, BorderRadius: 3, Background: "theme.success"}))
	return giode.Tooltip(chip, "AI agents can edit this file over MCP at http://"+addr+"/mcp")
}

// Layout draws the bar.
func (t *TopBar) Layout(gtx giode.Context) giode.Dimensions {
	return t.frame.Layout(gtx)
}

// leading is what follows the window controls: the logo, the menus and
// the tools.
func (t *TopBar) leading() giode.Element {
	return giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		t.menus, giode.Box(giode.Styles{Width: 1, Height: 18, Background: "theme.divider", Margin: giode.SymmetricInset(6, 0)}), t.tools)
}

// trailing is what comes before the window controls.
func (t *TopBar) trailing() giode.Element {
	return giode.Raw(func(gtx giode.Context) giode.Dimensions {
		return giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Padding: giode.Inset{Right: 6}},
			t.name, dirtyDot(t.s.Editor.Dirty), peopleStack(t.s), t.ai, t.zoom, t.export, t.share).Layout(gtx)
	})
}

// dirtyDot marks unsaved changes.
func dirtyDot(dirty bool) giode.Element {
	if !dirty {
		return giode.Box(giode.Styles{Width: 6})
	}
	return giode.Tooltip(giode.Box(giode.Styles{Width: 6, Height: 6, BorderRadius: 3, Background: "theme.muted"}), "Unsaved changes")
}
