package dialogs

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"designtool/ui/session"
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
	d.close = newCloseButton(func() { d.open = false })
	d.name = newVersionNameField().Submit(func(string) { d.saveNow() })
	d.save = saveVersionButton(d.saveNow)
	d.scroll = newDialogScroll(d.list)
	d.dialog = newDialog(&d.open, d.content)
	return d
}

// Show opens the dialog.
func (d *Versions) Show() { d.open = true }

func (d *Versions) saveNow() {
	_, err := d.s.Editor.SaveVersion(strings.TrimSpace(d.name.Text()))
	if err != nil {
		d.s.Error(err)
		return
	}
	d.name.SetText("")
}

func (d *Versions) list() giode.Element {
	vs := d.s.Editor.Doc.Versions
	if len(vs) == 0 {
		return d.emptyHistory()
	}
	kids := make([]giode.Element, 0, len(vs))
	for i := len(vs) - 1; i >= 0; i-- {
		kids = append(kids, versionRowFor(d.s, vs[i].ID).view(vs[i]))
	}
	return d.history(kids)
}

// Layout draws the dialog while open.
func (d *Versions) Layout(gtx giode.Context) giode.Dimensions { return d.dialog.Layout(gtx) }
