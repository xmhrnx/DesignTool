package canvas

import (
	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/ui/canvas/tools"
	"designtool/ui/canvas/viewport"
)

// The canvas is the tools' environment.

// Editor returns the editor.
func (c *Canvas) Editor() *editor.Editor { return c.ed }

// Viewport returns the camera.
func (c *Canvas) Viewport() *viewport.Viewport { return c.vp }

// EditText starts editing a text layer inline.
func (c *Canvas) EditText(n *model.Node) { c.text.start(n) }

// Scope returns the container entered by double click.
func (c *Canvas) Scope() *model.Node { return c.scope }

// SetScope enters a container (nil leaves).
func (c *Canvas) SetScope(n *model.Node) { c.scope = n }

// Feedback returns what the overlays draw for the tools.
func (c *Canvas) Feedback() *tools.Feedback { return &c.feedback }

// Escape cancels the current gesture, finishes the pen, leaves an
// entered container, or clears the selection, in that order.
func (c *Canvas) Escape() {
	switch {
	case c.text.editing != nil:
		c.text.finish()
	case c.kind == tools.Vector:
		c.SetTool(tools.Select)
	case c.kind != tools.Select:
		c.SetTool(tools.Select)
	case c.scope != nil:
		c.ed.Select(c.scope.ID)
		c.scope = nil
	case len(c.ed.Selection()) > 0:
		sel := c.ed.SelectedNodes()
		if p := sel[0].Parent(); p != nil && len(sel) == 1 && p.Parent() != nil {
			c.ed.Select(p.ID)
			return
		}
		c.ed.Select()
	}
}

// Editing reports whether a text layer is being edited.
func (c *Canvas) Editing() bool { return c.text.editing != nil }
