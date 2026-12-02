package dialogs

import (
	"strings"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/input"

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
	p.query = giode.Input.Text("Type a command…", st).Label("Command")
	p.query.Submit(func(string) {
		if m := p.matches(); len(m) > 0 {
			p.run(m[0])
		}
	})
	p.dialog = giode.Dialog(&p.open, p.content, panelStyles).Top(90).Padding(giode.UniformInset(10))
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

func (p *Palette) row(c *commands.Command, first bool) giode.Element {
	cmd := c
	return giode.Keyed("palette-row", c.ID, func() *giode.PressableElement {
		return giode.Pressable(func(s giode.PressState) giode.Element {
			bg := "transparent"
			if s.Hovered {
				bg = "theme.hover"
			}
			icon := cmd.Icon
			if icon == "" {
				icon = "chevron-right"
			}
			return giode.Row(giode.Styles{Width: -1, Gap: 10, Padding: giode.SymmetricInset(10, 7), BorderRadius: 6, Background: bg, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
				giode.Icon(icon, giode.Styles{Width: 15, Height: 15, Color: "theme.muted"}),
				giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, giode.Text(cmd.Label, theme.Body)),
				giode.Text(cmd.Group, theme.Subtle),
				giode.Text(giode.FormatShortcut(cmd.Shortcut), giode.Styles{Color: "theme.muted", FontSize: 11, FontFamily: "Go Mono"}))
		}).Label(cmd.Label).OnClick(func(giode.ClickEvent) { p.run(cmd) })
	})
}

func (p *Palette) content() giode.Element {
	kids := []giode.Element{p.query}
	for i, c := range p.matches() {
		kids = append(kids, p.row(c, i == 0))
	}
	return giode.Stack(giode.Styles{Width: 520, Gap: 2}, kids...)
}

// Layout draws the palette while open.
func (p *Palette) Layout(gtx giode.Context) giode.Dimensions { return p.dialog.Layout(gtx) }
