package shell

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/ui/commands"
	"designtool/ui/theme"
)

// shapeTools are the tools behind the shape button.
var shapeTools = []string{"tool.rect", "tool.ellipse", "tool.line", "tool.polygon", "tool.star"}

// ShapePicker is one control for the shape tools, drawn as a single
// button: its icon picks the last shape used, its arrow opens a menu of
// all of them.
type ShapePicker struct {
	reg     *commands.Registry
	current string
	pick    *giode.PressableElement
	tips    map[string]giode.Element
	more    giode.Element
	hover   [2]bool
}

// NewShapePicker builds the control and its menu once.
func NewShapePicker(reg *commands.Registry) *ShapePicker {
	p := &ShapePicker{reg: reg, current: shapeTools[0], tips: map[string]giode.Element{}}
	m := theme.Menu()
	for _, id := range shapeTools {
		c := reg.Get(id)
		m.Item(c.Label, func() { reg.Exec(id) }).Shortcut(c.Shortcut)
	}
	p.pick = shapeTrigger(func(s giode.PressState) giode.Element {
		p.hover[0] = s.Hovered
		return shapeIcon(reg, p)
	}).Label("Shape tool").OnClick(func(giode.ClickEvent) { reg.Exec(p.current) })
	p.more = m.Trigger(shapeTrigger(func(s giode.PressState) giode.Element {
		p.hover[1] = s.Hovered
		return shapeArrow(p)
	}).Label("All shape tools"))
	for _, id := range shapeTools {
		c := reg.Get(id)
		p.tips[id] = newShapePickerTooltip(p, c)
	}
	return p
}

// active reports whether a shape tool is in use, and makes it the
// button's tool.
func (p *ShapePicker) active() bool {
	for _, id := range shapeTools {
		if c := p.reg.Get(id); c.Checked != nil && c.Checked() {
			p.current = id
			return true
		}
	}
	return false
}

func (p *ShapePicker) fg() string {
	if p.active() {
		return "theme.primary"
	}
	return "theme.text"
}

func (p *ShapePicker) arrowColor() string {
	if p.active() {
		return "theme.primary"
	}
	return "theme.muted"
}

// Layout draws the button; its tooltip names the current shape.
func (p *ShapePicker) Layout(gtx giode.Context) giode.Dimensions {
	bg := "transparent"
	switch {
	case p.active():
		bg = "theme.active"
	case p.hover[0] || p.hover[1]:
		bg = "theme.hover"
	}
	return p.panelView(bg).Layout(gtx)
}
