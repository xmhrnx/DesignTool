package tools

import (
	"math"

	"gioui.org/io/pointer"

	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/geom/pathedit"
	"designtool/internal/model"
)

// penTool draws paths: a click adds a corner, a press-and-drag pulls out
// curve handles, clicking the first point closes the shape, a double
// click or Enter finishes an open path. Shift keeps segments at 45°.
type penTool struct {
	env      Env
	contour  pathedit.Contour
	dragging bool
	hover    *geom.Vec
}

func (t *penTool) Press(p Pointer) {
	pt := t.constrain(snapPoint(p.Doc), p.Shift)
	n := len(t.contour.Anchors)
	if n > 2 && t.contour.Anchors[0].At.Dist(pt)*t.env.Viewport().Scale() < 8 {
		t.contour.Closed = true
		t.finish()
		return
	}
	if p.Clicks >= 2 && n > 1 {
		t.finish()
		return
	}
	t.contour.Anchors = append(t.contour.Anchors, pathedit.Anchor{At: pt})
	t.dragging = true
	t.sync()
}

// constrain keeps the new segment at 45° steps with shift held.
func (t *penTool) constrain(v geom.Vec, on bool) geom.Vec {
	n := len(t.contour.Anchors)
	if !on || n == 0 {
		return v
	}
	last := t.contour.Anchors[n-1].At
	d := v.Sub(last)
	ang := math.Round(math.Atan2(d.Y, d.X)/(math.Pi/4)) * (math.Pi / 4)
	l := d.Len()
	return last.Add(geom.Vec{X: math.Cos(ang) * l, Y: math.Sin(ang) * l})
}

// Drag pulls the handles of the point just placed.
func (t *penTool) Drag(p Pointer) {
	n := len(t.contour.Anchors)
	if !t.dragging || n == 0 {
		return
	}
	a := &t.contour.Anchors[n-1]
	if a.At.Dist(p.Doc)*t.env.Viewport().Scale() > 2 {
		a.Mirror(p.Doc)
	}
	t.sync()
}

func (t *penTool) Release(Pointer) { t.dragging = false }

func (t *penTool) Move(p Pointer) {
	v := t.constrain(snapPoint(p.Doc), p.Shift)
	t.hover = &v
	t.sync()
}

// Cancel finishes the path drawn so far.
func (t *penTool) Cancel() { t.finish() }

// sync shows the path so far and a rubber band to the pointer.
func (t *penTool) sync() {
	f := t.env.Feedback()
	preview := t.contour
	preview.Anchors = append([]pathedit.Anchor(nil), t.contour.Anchors...)
	if t.hover != nil && !t.dragging && len(preview.Anchors) > 0 {
		preview.Anchors = append(preview.Anchors, pathedit.Anchor{At: *t.hover})
	}
	f.PenPath = pathedit.ToPath([]pathedit.Contour{preview})
	f.Anchors = marks([]pathedit.Contour{t.contour}, geom.Identity, nil)
}

// finish turns the contour into a vector layer.
func (t *penTool) finish() {
	c := t.contour
	t.contour, t.hover = pathedit.Contour{}, nil
	f := t.env.Feedback()
	f.PenPath, f.Anchors = nil, nil
	if len(c.Anchors) < 2 {
		return
	}
	e := t.env.Editor()
	parent := containerAt(e.Page(), c.Anchors[0].At, nil)
	cs := []pathedit.Contour{c}
	if parent != nil {
		pathedit.Transform(cs, parent.WorldTransform().Invert())
	}
	local, b := vectorFrom(pathedit.ToPath(cs))
	n := editor.NewNode(model.TypeVector)
	n.X, n.Y, n.W, n.H = b.X, b.Y, math.Max(b.W, 1), math.Max(b.H, 1)
	n.PathData = local.String()
	if c.Closed {
		n.Fills = []model.Paint{model.SolidHex("#d9d9d9")}
	}
	if _, err := e.Insert(parent, -1, n); err == nil {
		e.Select(n.ID)
	}
	t.env.SetTool(Select)
}

func (t *penTool) Cursor(Pointer) pointer.Cursor { return pointer.CursorCrosshair }
