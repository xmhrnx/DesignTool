package dialogs

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/scroll"

	"designtool/ui/commands"
	"designtool/ui/theme"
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
	d.close = widgets.NewIconButton("close", "Close", func() { d.open = false }).Size(26)
	d.scroll = giode.Scroll(d.list, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}})
	d.dialog = giode.Dialog(&d.open, d.content, panelStyles)
	return d
}

// Show opens the dialog.
func (d *Shortcuts) Show() { d.open = true }

func (d *Shortcuts) list() giode.Element {
	var cols []giode.Element
	for _, g := range []string{"Tools", "File", "Edit", "View", "Insert", "Arrange", "Help"} {
		rows := []giode.Element{giode.Text(g, theme.Strong)}
		for _, c := range d.reg.Group(g) {
			if c.Shortcut == "" {
				continue
			}
			rows = append(rows, giode.Row(giode.Styles{Width: -1, Justify: giode.JustifySpaceBetween, Wrap: giode.WrapNoWrap},
				giode.Text(c.Label, theme.Body),
				giode.Text(giode.FormatShortcut(c.Shortcut), giode.Styles{Color: "theme.muted", FontSize: 11, FontFamily: "Go Mono"})))
		}
		cols = append(cols, giode.Stack(giode.Styles{Width: -1, Gap: 6}, rows...))
	}
	return giode.Grid(giode.Styles{GridColumns: "1fr 1fr", Gap: 28, RowGap: 20, Width: -1, Padding: giode.Inset{Right: 12}}, cols...)
}

func (d *Shortcuts) content() giode.Element {
	return giode.Stack(giode.Styles{Width: 640, Height: 520, Gap: 14},
		header("Keyboard shortcuts", d.close),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, d.scroll))
}

// Layout draws the dialog while open.
func (d *Shortcuts) Layout(gtx giode.Context) giode.Dimensions { return d.dialog.Layout(gtx) }
