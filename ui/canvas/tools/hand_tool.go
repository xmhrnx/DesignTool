package tools

import (
	"gioui.org/io/pointer"

	"designtool/internal/geom"
)

// handTool pans the canvas.
type handTool struct {
	env  Env
	last geom.Vec
	down bool
}

func (t *handTool) Press(p Pointer) { t.last, t.down = p.Screen, true }

func (t *handTool) Drag(p Pointer) {
	vp := t.env.Viewport()
	vp.Pan = vp.Pan.Add(p.Screen.Sub(t.last))
	t.last = p.Screen
}

func (t *handTool) Release(Pointer) { t.down = false }
func (t *handTool) Move(Pointer)    {}
func (t *handTool) Cancel()         { t.down = false }

func (t *handTool) Cursor(Pointer) pointer.Cursor {
	if t.down {
		return pointer.CursorGrabbing
	}
	return pointer.CursorGrab
}
