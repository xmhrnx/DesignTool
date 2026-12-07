package ui

import (
	"image"

	"gioui.org/f32"

	"github.com/xmhrnx/giode"

	"designtool/internal/team"
	"designtool/ui/commands"
	"designtool/ui/dialogs"
	"designtool/ui/inspector"
	"designtool/ui/panels/left"
	"designtool/ui/panels/right"
	"designtool/ui/present"
	"designtool/ui/session"
	"designtool/ui/shell"
)

// root owns the window's view and the panels and dialogs in it.
type root struct {
	title     string // the window title last set
	saving    bool   // a save or autosave is writing
	s         *session.Session
	reg       *commands.Registry
	top       *shell.TopBar
	status    *shell.StatusBar
	left      *left.Panel
	right     *right.Panel
	export    *dialogs.Export
	variables *dialogs.Variables
	palette   *dialogs.Palette
	shortcuts *dialogs.Shortcuts
	about     *dialogs.About
	share     *dialogs.Share
	versions  *dialogs.Versions
	player    *present.Player
	playing   bool
	showLeft  bool
	showRight bool
	mcpAddr   string
}

func newRoot(s *session.Session, logo image.Image, mcpAddr string) *root {
	r := &root{s: s, showLeft: true, showRight: true, mcpAddr: mcpAddr}
	r.reg = commands.Build(s, r)
	r.top = shell.NewTopBar(s, r.reg, mcpAddr)
	r.status = shell.NewStatusBar(s)
	canvasMenu := shell.NewCanvasMenu(r.reg)
	r.left = left.New(s, canvasMenu)
	r.export = dialogs.NewExport(s)
	r.variables = dialogs.NewVariables(s)
	r.palette = dialogs.NewPalette(r.reg)
	r.shortcuts = dialogs.NewShortcuts(r.reg)
	r.about = dialogs.NewAbout(logo, mcpAddr)
	r.share = dialogs.NewShare(s)
	r.versions = dialogs.NewVersions(s)
	r.player = present.New(s, s.Canvas.Scene(), func() { r.playing = false })
	design := inspector.New(s, r.reg, inspector.Hooks{ShowVariables: r.ShowVariables, Export: r.Export})
	r.right = right.New(design, right.NewPrototypeTab(s), right.NewCodeTab(s), right.NewCommentsTab(s))
	s.Canvas.Comments().OnOpen = func() {
		r.showRight = true
		r.right.ShowTab(right.TabComments)
		if s.Canvas.Comments().Draft != nil {
			r.right.Comments().FocusDraft()
		}
	}
	s.Canvas.OnPresence(s.Collab.SetPresence, func() ([]team.Participant, string) { return s.Team.List(), s.Collab.MeID() })
	s.Canvas.OnContextMenu(func(at f32.Point) { canvasMenu.OpenAt(at) })
	s.Editor.OnChange(func() {
		if s.App != nil {
			s.App.Window().Invalidate()
		}
	})
	return r
}

// view is the whole window, rebuilt every frame.
func (r *root) view() giode.Element {
	r.syncTitle()
	if r.playing {
		giode.Shortcuts(
			giode.Shortcut("Esc", r.player.Exit),
			giode.Shortcut("Backspace", func() { r.player.Back() }),
			giode.Shortcut("R", r.player.Restart),
		)
		return giode.Stack(giode.Styles{Width: -1, Height: -1, Background: "#1b1b1f"}, r.top, r.player, r.s.Toaster)
	}
	r.reg.Shortcuts()
	r.watchKeys()
	middle := []giode.Element{}
	if r.showLeft {
		middle = append(middle, r.left)
	}
	middle = append(middle, giode.Box(giode.Styles{FlexGrow: 1, Width: -1, Height: -1}, r.s.Canvas))
	if r.showRight {
		middle = append(middle, r.right)
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Background: "theme.background"},
		r.top,
		giode.Row(giode.Styles{Width: -1, FlexGrow: 1, Wrap: giode.WrapNoWrap}, middle...),
		r.status,
		r.export, r.variables, r.palette, r.shortcuts, r.about, r.share, r.versions,
		r.s.Toaster,
	)
}

// watchKeys tracks the space bar for panning.
func (r *root) watchKeys() {
	giode.WatchKeys(func(e giode.KeyEvent) {
		if e.Name == giode.KeySpace {
			r.s.Canvas.SetSpace(e.State == giode.KeyPress)
		}
	})
}

// Dialog and panel hooks for the commands.

// ShowVariables opens the variables dialog.
func (r *root) ShowVariables() { r.variables.Show() }

// ShowPalette opens the command palette.
func (r *root) ShowPalette() { r.palette.Show() }

// ShowShortcuts opens the shortcuts list.
func (r *root) ShowShortcuts() { r.shortcuts.Show() }

// Present plays the prototype from the selected frame or a flow start.
func (r *root) Present() {
	if !r.player.Start("") {
		r.s.Notify("Add a frame to present")
		return
	}
	r.playing = true
}

// ShowShare opens the share dialog.
func (r *root) ShowShare() { r.share.Show() }

// ShowVersions opens the version history.
func (r *root) ShowVersions() { r.versions.Show() }

// ShowComments opens the comments panel.
func (r *root) ShowComments() {
	r.showRight = true
	r.right.ShowTab(right.TabComments)
}

// ShowAbout opens the about dialog.
func (r *root) ShowAbout() { r.about.Show() }

// Export opens the export dialog.
func (r *root) Export() { r.export.Show() }

// ToggleLeftPanel shows or hides the left panel.
func (r *root) ToggleLeftPanel() { r.showLeft = !r.showLeft }

// ToggleRightPanel shows or hides the right panel.
func (r *root) ToggleRightPanel() { r.showRight = !r.showRight }
