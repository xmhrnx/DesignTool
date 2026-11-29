package tools

import (
	"gioui.org/io/pointer"

	"designtool/internal/hittest"
)

// commentTool drops a comment pin where it's clicked, attached to the
// top-level frame there so the pin moves with it.
type commentTool struct{ env Env }

func (t *commentTool) Press(p Pointer) {
	var anchor = hittest.Path(t.env.Editor().Page(), p.Doc, 0)
	if len(anchor) > 0 {
		t.env.NewComment(p.Doc, anchor[0])
		return
	}
	t.env.NewComment(p.Doc, nil)
}

func (t *commentTool) Drag(Pointer)                  {}
func (t *commentTool) Release(Pointer)               {}
func (t *commentTool) Move(Pointer)                  {}
func (t *commentTool) Cancel()                       {}
func (t *commentTool) Cursor(Pointer) pointer.Cursor { return pointer.CursorCrosshair }
