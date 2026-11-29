package tools

import (
	"math"

	"gioui.org/io/pointer"

	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// penTool clicks out straight path segments; clicking the first point
// closes the shape, a double click or Enter finishes an open path.
type penTool struct {
	env Env
	pts []geom.Vec
}

func (t *penTool) Press(p Pointer) {
	pt := t.constrain(snapPoint(p.Doc), p.Shift)
	if len(t.pts) > 2 && t.pts[0].Dist(pt)*t.env.Viewport().Scale() < 8 {
		t.finish(true)
		return
	}
	if p.Clicks >= 2 && len(t.pts) > 1 {
		t.finish(false)
		return
	}
	t.pts = append(t.pts, pt)
	t.sync()
}

func (t *penTool) constrain(v geom.Vec, on bool) geom.Vec {
	if !on || len(t.pts) == 0 {
		return v
	}
	last := t.pts[len(t.pts)-1]
	d := v.Sub(last)
	ang := math.Round(math.Atan2(d.Y, d.X)/(math.Pi/4)) * (math.Pi / 4)
	l := d.Len()
	return last.Add(geom.Vec{X: math.Cos(ang) * l, Y: math.Sin(ang) * l})
}

func (t *penTool) Drag(Pointer)    {}
func (t *penTool) Release(Pointer) {}

func (t *penTool) Move(p Pointer) {
	v := t.constrain(snapPoint(p.Doc), p.Shift)
	t.env.Feedback().PenHover = &v
}

// Cancel finishes the path drawn so far.
func (t *penTool) Cancel() { t.finish(false) }

func (t *penTool) sync() {
	t.env.Feedback().PenPoints = append([]geom.Vec(nil), t.pts...)
}

// finish turns the points into a vector layer.
func (t *penTool) finish(closed bool) {
	pts := t.pts
	t.pts = nil
	f := t.env.Feedback()
	f.PenPoints, f.PenHover = nil, nil
	if len(pts) < 2 {
		return
	}
	e := t.env.Editor()
	parent := containerAt(e.Page(), pts[0], nil)
	var path geom.Path
	for i, v := range pts {
		k := geom.SegLine
		if i == 0 {
			k = geom.SegMove
		}
		path = append(path, geom.Segment{Kind: k, Pts: [3]geom.Vec{editor.PageToLocal(parent, v)}})
	}
	if closed {
		path = append(path, geom.Segment{Kind: geom.SegClose})
	}
	b := path.Bounds()
	n := editor.NewNode(model.TypeVector)
	n.X, n.Y, n.W, n.H = b.X, b.Y, math.Max(b.W, 1), math.Max(b.H, 1)
	n.PathData = path.Transform(geom.Translate(-b.X, -b.Y)).String()
	if closed {
		n.Fills = []model.Paint{model.SolidHex("#d9d9d9")}
	}
	if _, err := e.Insert(parent, -1, n); err == nil {
		e.Select(n.ID)
	}
	t.env.SetTool(Select)
}

func (t *penTool) Cursor(Pointer) pointer.Cursor { return pointer.CursorCrosshair }
