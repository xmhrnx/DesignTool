package dialogs

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"designtool/ui/commands"
	"designtool/ui/widgets"
)

// Shortcuts lists every keyboard shortcut by menu.
type Shortcuts struct {
	reg    *commands.Registry
	open   bool
	dialog *giode.DialogElement
	scroll *scroll.Scroll
	close  *widgets.IconButton
}

// NewShortcuts builds the dialog once.
func NewShortcuts(reg *commands.Registry) *Shortcuts {
	d := &Shortcuts{reg: reg}
	d.close = newCloseButton(func() { d.open = false })
	d.scroll = newDialogScroll(d.list)
	d.dialog = newDialog(&d.open, d.content)
	return d
}

// Show opens the dialog.
func (d *Shortcuts) Show() { d.open = true }

func (d *Shortcuts) list() giode.Element {
	var cols []giode.Element
	for _, g := range []string{"Tools", "File", "Edit", "View", "Insert", "Arrange", "Help"} {
		var rows []giode.Element
		for _, c := range d.reg.Group(g) {
			if c.Shortcut == "" {
				continue
			}
			rows = append(rows, d.shortcutRow(c))
		}
		cols = append(cols, d.shortcutGroup(g, rows))
	}
	return d.listGrid(cols)
}

// Layout draws the dialog while open.
func (d *Shortcuts) Layout(gtx giode.Context) giode.Dimensions { return d.dialog.Layout(gtx) }
