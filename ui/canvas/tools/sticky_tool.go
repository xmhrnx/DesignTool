package tools

import "gioui.org/io/pointer"

// stickyTool places a sticky note where it's clicked and starts typing
// in it.
type stickyTool struct{ env Env }

func (t *stickyTool) Press(p Pointer) {
	e := t.env.Editor()
	_, label, err := e.AddSticky("", snapPoint(p.Doc), "")
	if err != nil {
		return
	}
	t.env.SetTool(Select)
	t.env.EditText(label)
}

func (t *stickyTool) Drag(Pointer)                  {}
func (t *stickyTool) Release(Pointer)               {}
func (t *stickyTool) Move(Pointer)                  {}
func (t *stickyTool) Cancel()                       {}
func (t *stickyTool) Cursor(Pointer) pointer.Cursor { return pointer.CursorCrosshair }
