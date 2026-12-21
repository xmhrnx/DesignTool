package tools

import (
	"gioui.org/io/pointer"

	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/internal/raster"
	"designtool/internal/shape"
)

// eyedropper samples once on press, before changing any selected layer.
type eyedropper struct{ env Env }

func (t *eyedropper) Press(p Pointer) {
	e := t.env.Editor()
	bg := t.env.Background()
	color, err := raster.SamplePage(e.Doc, e.Page(), p.Doc, raster.Options{Scale: t.env.Viewport().Scale(), Background: &bg})
	applied := err == nil && applySample(e, color)
	t.env.ColorPicked(color, applied, err)
	t.env.SetTool(Select)
}

// Open paths use the sampled color for their stroke. Leave the other
// paints and bindings alone, and let one Undo restore all of the targets.
func applySample(e *editor.Editor, c model.Color) bool {
	applied := false
	e.Begin("Pick color")
	defer e.Commit()
	for _, n := range e.SelectedNodes() {
		if n.Type == model.TypeGroup || !editor.StyleEditable(n) {
			continue
		}
		e.Update(n.ID, func(n *model.Node) {
			key := model.BindFill
			if shape.IsOpenPath(n) {
				key = model.BindStroke
				n.Strokes = []model.Paint{model.Solid(c)}
				n.MarkOverride("strokes")
				if n.Stroke.Weight == 0 {
					n.Stroke.Weight = 1
					n.MarkOverride("stroke")
				}
			} else {
				n.Fills = []model.Paint{model.Solid(c)}
				n.FillStyleID = ""
				n.MarkOverride("fills")
				n.MarkOverride("fillStyleId")
			}
			if _, ok := n.Bindings[key]; ok {
				delete(n.Bindings, key)
				n.MarkOverride("bindings")
			}
		})
		applied = true
	}
	return applied
}

func (t *eyedropper) Drag(Pointer)                  {}
func (t *eyedropper) Release(Pointer)               {}
func (t *eyedropper) Move(Pointer)                  {}
func (t *eyedropper) Cancel()                       {}
func (t *eyedropper) Cursor(Pointer) pointer.Cursor { return pointer.CursorCrosshair }
