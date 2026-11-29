package commands

import "designtool/ui/canvas/tools"

// toolDefs are the drawing tools with their keys and icons.
var toolDefs = []struct {
	kind  tools.Kind
	label string
	key   string
	icon  string
}{
	{tools.Select, "Move", "V", "move"},
	{tools.FrameTool, "Frame", "F", "frame"},
	{tools.Section, "Section", "Shift+S", "section"},
	{tools.Rect, "Rectangle", "R", "rect"},
	{tools.Ellipse, "Ellipse", "O", "ellipse"},
	{tools.Line, "Line", "L", "line"},
	{tools.Polygon, "Polygon", "Shift+P", "polygon"},
	{tools.Star, "Star", "Shift+X", "star"},
	{tools.Pen, "Pen", "P", "pen"},
	{tools.Text, "Text", "T", "text"},
	{tools.Hand, "Hand", "H", "hand"},
	{tools.Sticky, "Sticky note", "S", "sticky"},
	{tools.Connector, "Connector (Shift: elbow)", "X", "connector"},
	{tools.Comment, "Comment", "C", "comment"},
}

func (r *Registry) toolCommands() {
	c := r.s.Canvas
	for _, d := range toolDefs {
		k := d.kind
		r.add(&Command{ID: "tool." + string(k), Label: d.label, Group: "Tools", Shortcut: d.key, Icon: d.icon,
			Run: func() { c.SetTool(k) }, Checked: func() bool { return c.Tool() == k }})
	}
	r.add(&Command{ID: "tool.frameAlt", Label: "Frame", Group: "hidden", Shortcut: "A", Run: func() { c.SetTool(tools.FrameTool) }})
}
