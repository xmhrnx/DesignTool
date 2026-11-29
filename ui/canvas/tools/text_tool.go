package tools

import (
	"gioui.org/io/pointer"

	"designtool/internal/editor"
	"designtool/internal/hittest"
	"designtool/internal/model"
)

// textTool places a text layer and starts editing it, or edits the text
// layer clicked.
type textTool struct{ env Env }

func (t *textTool) Press(p Pointer) {
	e := t.env.Editor()
	if hit := hittest.At(e.Page(), p.Doc, hittest.Options{Deep: true}); hit != nil && hit.Type == model.TypeText {
		e.Select(hit.ID)
		t.env.EditText(hit)
		t.env.SetTool(Select)
		return
	}
	parent := containerAt(e.Page(), p.Doc, nil)
	n := editor.NewNode(model.TypeText)
	n.Text.Characters = ""
	n.Name = "Text"
	local := editor.PageToLocal(parent, snapPoint(p.Doc))
	n.X, n.Y = local.X, local.Y-n.Text.Style.EffectiveLineHeight()/2
	if _, err := e.Insert(parent, -1, n); err != nil {
		return
	}
	e.Select(n.ID)
	t.env.SetTool(Select)
	t.env.EditText(n)
}

func (t *textTool) Drag(Pointer)                  {}
func (t *textTool) Release(Pointer)               {}
func (t *textTool) Move(Pointer)                  {}
func (t *textTool) Cancel()                       {}
func (t *textTool) Cursor(Pointer) pointer.Cursor { return pointer.CursorText }
