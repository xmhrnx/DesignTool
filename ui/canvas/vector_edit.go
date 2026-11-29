package canvas

import (
	"designtool/internal/model"
	"designtool/ui/canvas/tools"
)

// EditPath starts editing the selected layer's points, flattening a
// shape into a vector first.
func (c *Canvas) EditPath() bool {
	sel := c.ed.SelectedNodes()
	if len(sel) != 1 || sel[0].Locked {
		return false
	}
	n := sel[0]
	switch n.Type {
	case model.TypeVector:
	case model.TypeRectangle, model.TypeEllipse, model.TypePolygon, model.TypeStar, model.TypeLine:
		c.ed.Flatten(n.ID)
	default:
		return false
	}
	c.tool.Cancel()
	c.kind = tools.Vector
	c.tool = tools.NewVectorEdit(c, n)
	if c.onTool != nil {
		c.onTool(c.kind)
	}
	return true
}

// EditingPath reports whether vector points are being edited.
func (c *Canvas) EditingPath() bool { return c.kind == tools.Vector }

// DeletePathPoint removes the selected point while editing a path.
func (c *Canvas) DeletePathPoint() {
	if t, ok := c.tool.(*tools.VectorEdit); ok {
		t.DeleteSelected()
	}
}
