package shell

import (
	"github.com/xmhrnx/giode"

	"designtool/ui/commands"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// shapeTools are the tools behind the shape button.
var shapeTools = []string{"tool.rect", "tool.ellipse", "tool.line", "tool.polygon", "tool.star"}

// ShapePicker is one button for the shape tools: it shows the last one
// used and a menu with all of them.
type ShapePicker struct {
	reg     *commands.Registry
	current string
	buttons map[string]*widgets.IconButton
	more    giode.Element
}

// NewShapePicker builds the button and its menu once.
func NewShapePicker(reg *commands.Registry) *ShapePicker {
	p := &ShapePicker{reg: reg, current: shapeTools[0], buttons: map[string]*widgets.IconButton{}}
	m := theme.Menu()
	for _, id := range shapeTools {
		c := reg.Get(id)
		m.Item(c.Label, func() { reg.Exec(id) }).Shortcut(c.Shortcut)
		p.buttons[id] = widgets.NewIconButton(c.Icon, c.Label+"  "+giode.FormatShortcut(c.Shortcut), func() { reg.Exec(id) }).
			Size(30).Active(c.Checked)
	}
	p.more = m.Trigger(giode.Pressable(func(s giode.PressState) giode.Element {
		bg := "transparent"
		if s.Hovered {
			bg = "theme.hover"
		}
		return giode.Box(giode.Styles{Width: 14, Height: 30, BorderRadius: 4, Background: bg, Align: giode.AlignCenter, Justify: giode.JustifyCenter},
			giode.Icon("chevron-down", giode.Styles{Width: 10, Height: 10, Color: "theme.muted"}))
	}).Label("Shape tools"))
	return p
}

// follow makes a shape tool in use the button's tool.
func (p *ShapePicker) follow() {
	for _, id := range shapeTools {
		if c := p.reg.Get(id); c.Checked != nil && c.Checked() {
			p.current = id
			return
		}
	}
}

// Layout draws the button and the menu arrow.
func (p *ShapePicker) Layout(gtx giode.Context) giode.Dimensions {
	p.follow()
	return giode.Row(giode.Styles{Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, p.buttons[p.current], p.more).Layout(gtx)
}
