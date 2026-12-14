package shell

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/ui/commands"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// TopBar holds the menus, tools, document name and view controls.
type TopBar struct {
	s      *session.Session
	menus  *MenuBar
	tools  *ToolStrip
	name   *widgets.TextField
	zoom   *ZoomMenu
	export *widgets.IconButton
	share  *widgets.TextButton
	ai     giode.Element
	frame  *giode.TitleBarElement
}

// NewTopBar builds the bar once.
func NewTopBar(s *session.Session, reg *commands.Registry, mcpAddr string) *TopBar {
	t := &TopBar{s: s, menus: NewMenuBar(reg), tools: NewToolStrip(reg), zoom: NewZoomMenu(s, reg)}
	t.name = widgets.NewTextField("Untitled", func() string { return s.Editor.Doc.Name }, func(v string) {
		s.Editor.RenameDocument(v)
	})
	t.name.Input().Styles(giode.Styles{FontSize: theme.FontTitle, FontWeight: giode.FontWeightSemiBold, Color: "theme.text",
		Background: "transparent", BorderColor: "transparent", Padding: giode.SymmetricInset(6, 4), Width: 96, TextAlign: giode.TextAlignEnd})
	t.export = widgets.NewIconButton("download", "Export  "+giode.FormatShortcut("Mod+Shift+E"), func() { reg.Exec("file.export") })
	t.share = widgets.NewTextButton("Share", "share", true, func() { reg.Exec("file.share") })

	t.ai = aiBadge(mcpAddr)
	// The window keeps its native frame: the bar draws no window
	// buttons, and on macOS leaves room for the traffic lights.
	t.frame = t.titleBar()
	return t
}

// Layout draws the bar.
func (t *TopBar) Layout(gtx giode.Context) giode.Dimensions {
	return t.frame.Layout(gtx)
}

func (t *TopBar) dirtyIndicator(gtx giode.Context) giode.Dimensions {
	return dirtyDot(t.s.Editor.Dirty).Layout(gtx)
}

func (t *TopBar) participants(gtx giode.Context) giode.Dimensions {
	return peopleStack(t.s).Layout(gtx)
}
