package shell

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/ui/commands"
	"designtool/ui/widgets"
)

// toolGroups lay the tool buttons out with gaps between groups.
var toolGroups = [][]string{
	{"tool.select", "tool.hand"},
	{"tool.frame", "tool.section"},
	{"shapes", "tool.pen", "tool.text", "tool.eyedropper"},
	{"tool.sticky", "tool.connector", "tool.comment"},
	{"insert.component", "insert.autolayout"},
	{"view.present"},
}

// ToolStrip is the row of tool buttons in the top bar.
type ToolStrip struct {
	groups [][]giode.Element
}

// NewToolStrip builds a button per tool command.
func NewToolStrip(reg *commands.Registry) *ToolStrip {
	t := &ToolStrip{}
	for _, g := range toolGroups {
		var row []giode.Element
		for _, id := range g {
			if id == "shapes" {
				row = append(row, NewShapePicker(reg))
				continue
			}
			c := reg.Get(id)
			if c == nil {
				continue
			}
			label := c.Label
			if c.Shortcut != "" {
				label += "  " + giode.FormatShortcut(c.Shortcut)
			}
			b := widgets.NewIconButton(c.Icon, label, func() { reg.Exec(c.ID) }).Size(30)
			if c.Checked != nil {
				b.Active(c.Checked)
			}
			row = append(row, b)
		}
		t.groups = append(t.groups, row)
	}
	return t
}

// Layout draws the strip.
func (t *ToolStrip) Layout(gtx giode.Context) giode.Dimensions {
	var kids []giode.Element
	for i, g := range t.groups {
		if i > 0 {
			kids = append(kids, t.toolDivider())
		}
		kids = append(kids, g...)
	}
	return t.toolRow(kids).Layout(gtx)
}
