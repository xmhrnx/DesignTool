package dialogs

import (
	"strings"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/input"
	"github.com/xmhrnx/giode/ui/components/scroll"

	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// Versions lists the named versions kept in the file, saves new ones and
// restores old ones.
type Versions struct {
	s      *session.Session
	open   bool
	dialog *giode.DialogElement
	scroll *scroll.Scroll
	close  *widgets.IconButton
	name   *input.Input
	save   *widgets.TextButton
}

// NewVersions builds the dialog once.
func NewVersions(s *session.Session) *Versions {
	d := &Versions{s: s}
	d.close = widgets.NewIconButton("close", "Close", func() { d.open = false }).Size(26)
	d.name = giode.Input.Text("Name this version", theme.Field).Label("Version name").Submit(func(string) { d.saveNow() })
	d.save = widgets.NewTextButton("Save version", "save", true, d.saveNow)
	d.scroll = giode.Scroll(d.list, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}})
	d.dialog = giode.Dialog(&d.open, d.content, panelStyles)
	return d
}

// Show opens the dialog.
func (d *Versions) Show() { d.open = true }

func (d *Versions) saveNow() {
	_, err := d.s.Editor.SaveVersion(strings.TrimSpace(d.name.Text()))
	d.s.Error(err)
	d.name.SetText("")
}

func (d *Versions) content() giode.Element {
	return giode.Stack(giode.Styles{Width: 460, Gap: 14},
		header("Version history", d.close),
		note("Versions are kept inside the file. Restoring one brings back its pages, variables and styles; the current state is saved as a version first, and Undo reverses it."),
		giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1}, d.name), d.save),
		giode.Box(giode.Styles{Width: -1, Height: 320}, d.scroll),
	)
}

func (d *Versions) list() giode.Element {
	vs := d.s.Editor.Doc.Versions
	if len(vs) == 0 {
		return giode.Box(giode.Styles{Padding: giode.SymmetricInset(0, 16)}, note("No versions yet."))
	}
	kids := make([]giode.Element, 0, len(vs))
	for i := len(vs) - 1; i >= 0; i-- {
		kids = append(kids, versionRowFor(d.s, vs[i].ID).view(vs[i]))
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 2, Padding: giode.Inset{Right: 8}}, kids...)
}

// Layout draws the dialog while open.
func (d *Versions) Layout(gtx giode.Context) giode.Dimensions { return d.dialog.Layout(gtx) }
