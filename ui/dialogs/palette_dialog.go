package dialogs

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"designtool/ui/commands"
	"designtool/ui/theme"
)

// Palette finds and runs any command by typing part of its name.
type Palette struct {
	reg    *commands.Registry
	open   bool
	dialog *giode.DialogElement
	query  *input.Input
}

// NewPalette builds the palette once.
func NewPalette(reg *commands.Registry) *Palette {
	p := &Palette{reg: reg}
	st := theme.Field
	st.FontSize = 14
	st.Padding = giode.SymmetricInset(10, 8)
	p.query = newCommandQuery(st)
	p.query.Submit(func(string) {
		if m := p.matches(); len(m) > 0 {
			p.run(m[0])
		}
	})
	p.dialog = newPaletteDialog(p)
	return p
}

// Show opens the palette.
func (p *Palette) Show() {
	p.open = true
	p.query.SetText("")
	p.query.Focus()
}

func (p *Palette) run(c *commands.Command) {
	p.open = false
	if c.Allowed() {
		c.Run()
	}
}

// matches lists the commands whose label contains every typed word.
func (p *Palette) matches() []*commands.Command {
	words := strings.Fields(strings.ToLower(p.query.Text()))
	var out []*commands.Command
	for _, c := range p.reg.All() {
		if c.Group == "hidden" {
			continue
		}
		label := strings.ToLower(c.Group + " " + c.Label)
		ok := true
		for _, w := range words {
			ok = ok && strings.Contains(label, w)
		}
		if ok {
			out = append(out, c)
		}
		if len(out) == 12 {
			break
		}
	}
	return out
}

func (p *Palette) row(cmd *commands.Command) giode.Element {
	return giode.Keyed("palette-row", cmd.ID, func() *giode.PressableElement {
		return dialogChoice(cmd.Label, func(s giode.PressState) giode.Element {
			bg := "transparent"
			if s.Hovered {
				bg = "theme.hover"
			}
			icon := cmd.Icon
			if icon == "" {
				icon = "chevron-right"
			}
			return p.rowView(bg, icon, cmd)
		}, func(giode.ClickEvent) { p.run(cmd) })
	})
}

func (p *Palette) results() []giode.Element {
	var rows []giode.Element
	for _, c := range p.matches() {
		rows = append(rows, p.row(c))
	}
	return rows
}

// Layout draws the palette while open.
func (p *Palette) Layout(gtx giode.Context) giode.Dimensions { return p.dialog.Layout(gtx) }
