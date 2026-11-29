package tools

import (
	"gioui.org/io/pointer"

	"designtool/internal/geom"
	"designtool/internal/hittest"
	"designtool/internal/model"
)

// drag is one gesture of the select tool.
type drag interface {
	move(p Pointer)
	end(p Pointer)
	cancel()
}

// selectTool selects, moves, resizes and rotates layers and draws
// marquees.
type selectTool struct {
	env     Env
	active  drag
	pending *pendingMove
}

// pendingMove is a press on a layer that becomes a move once the
// pointer travels far enough.
type pendingMove struct {
	start Pointer
}

// dragThreshold is how far (screen pixels) a press moves before it's a drag.
const dragThreshold = 3

func newSelectTool(env Env) *selectTool { return &selectTool{env: env} }

func (t *selectTool) toScreen() geom.Affine { return t.env.Viewport().Transform() }

func (t *selectTool) Press(p Pointer) {
	e := t.env.Editor()
	sel := e.SelectedNodes()
	if f, ok := SelectionFrame(sel); ok && !hasLocked(sel) {
		if h, ok := handleAt(f, t.toScreen(), p.Screen); ok {
			t.active = newResizeDrag(t.env, sel, f, h, p)
			return
		}
		if len(sel) == 1 && rotateZoneAt(f, t.toScreen(), p.Screen) {
			t.active = newRotateDrag(t.env, sel[0], p)
			return
		}
	}
	opts := hittest.Options{Deep: p.Mod, Scope: t.env.Scope(), Tolerance: 3 / t.env.Viewport().Scale()}
	hit := hittest.At(e.Page(), p.Doc, opts)
	if p.Clicks >= 2 && hit != nil {
		t.doubleClick(hit, p)
		return
	}
	if hit == nil {
		if t.env.Scope() != nil {
			t.env.SetScope(nil)
		}
		if !p.Shift {
			e.Select()
		}
		t.active = newMarqueeDrag(t.env, p)
		return
	}
	switch {
	case p.Shift:
		e.ToggleSelected(hit.ID)
	case !e.IsSelected(hit.ID):
		e.Select(hit.ID)
	}
	if e.IsSelected(hit.ID) {
		t.pending = &pendingMove{start: p}
	}
}

// doubleClick edits text, or enters a container and selects inside it.
func (t *selectTool) doubleClick(hit *model.Node, p Pointer) {
	e := t.env.Editor()
	if hit.Type == model.TypeText {
		e.Select(hit.ID)
		t.env.EditText(hit)
		return
	}
	if hit.Type == model.TypeVector {
		e.Select(hit.ID)
		t.env.EditPath()
		return
	}
	if len(hit.Children) > 0 {
		t.env.SetScope(hit)
		if inner := hittest.At(e.Page(), p.Doc, hittest.Options{Scope: hit}); inner != nil && inner != hit {
			e.Select(inner.ID)
			if inner.Type == model.TypeText {
				t.env.EditText(inner)
			}
		}
	}
}

func (t *selectTool) Drag(p Pointer) {
	if t.pending != nil {
		if p.Screen.Dist(t.pending.start.Screen) < dragThreshold {
			return
		}
		start := t.pending.start
		t.pending = nil
		t.active = newMoveDrag(t.env, start)
	}
	if t.active != nil {
		t.active.move(p)
	}
}

func (t *selectTool) Release(p Pointer) {
	t.pending = nil
	if t.active != nil {
		t.active.end(p)
		t.active = nil
	}
}

func (t *selectTool) Move(p Pointer) {
	if t.active != nil {
		return
	}
	e := t.env.Editor()
	hover := hittest.At(e.Page(), p.Doc, hittest.Options{Deep: p.Mod, Scope: t.env.Scope(), Tolerance: 3 / t.env.Viewport().Scale()})
	t.env.Feedback().Hover = hover
}

func (t *selectTool) Cancel() {
	t.pending = nil
	if t.active != nil {
		t.active.cancel()
		t.active = nil
	}
}

func (t *selectTool) Cursor(p Pointer) pointer.Cursor {
	sel := t.env.Editor().SelectedNodes()
	if f, ok := SelectionFrame(sel); ok && t.active == nil && !hasLocked(sel) {
		rot := 0.0
		if len(sel) == 1 {
			rot = sel[0].Rotation
		}
		if h, ok := handleAt(f, t.toScreen(), p.Screen); ok {
			return cursorFor(h, rot)
		}
		if len(sel) == 1 && rotateZoneAt(f, t.toScreen(), p.Screen) {
			return pointer.CursorCrosshair
		}
	}
	if _, ok := t.active.(*moveDrag); ok {
		return pointer.CursorDefault
	}
	return pointer.CursorDefault
}

func hasLocked(ns []*model.Node) bool {
	for _, n := range ns {
		if n.Locked {
			return true
		}
	}
	return false
}
