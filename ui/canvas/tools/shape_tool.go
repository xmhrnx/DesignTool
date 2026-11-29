package tools

import (
	"math"

	"gioui.org/io/pointer"

	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// shapeTool drags out frames, sections, rectangles, ellipses, lines,
// polygons and stars.
type shapeTool struct {
	env     Env
	kind    Kind
	node    *model.Node
	parent  *model.Node
	start   geom.Vec
	dragged bool
}

func (t *shapeTool) Press(p Pointer) {
	e := t.env.Editor()
	t.start, t.dragged = snapPoint(p.Doc), false
	t.parent = nil
	if t.kind != Section {
		t.parent = containerAt(e.Page(), t.start, nil)
	}
	e.Begin("Create " + string(t.kind))
	n := editor.NewNode(nodeType(t.kind))
	local := editor.PageToLocal(t.parent, t.start)
	n.X, n.Y, n.W, n.H = local.X, local.Y, 1, 1
	if t.kind == Line {
		n.H = 0
	}
	if t.parent != nil && t.parent.HasAutoLayout() {
		n.LayoutChild.Absolute = false
	}
	var err error
	if t.node, err = e.Insert(t.parent, -1, n); err != nil {
		t.node = nil
		e.Commit()
	}
}

func (t *shapeTool) Drag(p Pointer) {
	if t.node == nil {
		return
	}
	t.dragged = true
	end := snapPoint(p.Doc)
	if t.kind == Line {
		t.placeLine(end, p.Shift)
		return
	}
	d := end.Sub(t.start)
	if p.Shift {
		s := math.Max(math.Abs(d.X), math.Abs(d.Y))
		d = geom.Vec{X: math.Copysign(s, d.X), Y: math.Copysign(s, d.Y)}
	}
	a, b := t.start, t.start.Add(d)
	if p.Alt {
		a = t.start.Sub(d)
	}
	t.setPageRect(geom.RectFromPoints(a, b))
}

// setPageRect places the new layer on a page rectangle.
func (t *shapeTool) setPageRect(r geom.Rect) {
	e := t.env.Editor()
	lo := editor.PageToLocal(t.parent, r.Min())
	hi := editor.PageToLocal(t.parent, r.Max())
	e.SetBounds(t.node.ID, geom.RectFromPoints(lo, hi))
	e.Flush()
}

// placeLine sets a line from the start to end, at 45° steps with shift.
func (t *shapeTool) placeLine(end geom.Vec, constrain bool) {
	d := end.Sub(t.start)
	ang := math.Atan2(d.Y, d.X) * 180 / math.Pi
	if constrain {
		ang = math.Round(ang/45) * 45
		l := d.Len()
		d = geom.Vec{X: math.Cos(ang*math.Pi/180) * l, Y: math.Sin(ang*math.Pi/180) * l}
	}
	c := t.start.Add(d.Mul(0.5))
	local := editor.PageToLocal(t.parent, c)
	l := d.Len()
	e := t.env.Editor()
	e.Update(t.node.ID, func(n *model.Node) {
		n.W, n.H = l, 0
		n.X, n.Y = local.X-l/2, local.Y
		n.Rotation = ang
	})
	e.Flush()
}

func (t *shapeTool) Release(p Pointer) {
	e := t.env.Editor()
	if t.node == nil {
		return
	}
	if !t.dragged {
		w, h := 100.0, 100.0
		if t.kind == Line {
			h = 0
		}
		if t.kind == Section {
			w, h = 800, 600
		}
		local := editor.PageToLocal(t.parent, t.start)
		e.SetBounds(t.node.ID, geom.Rect{X: local.X, Y: local.Y, W: w, H: h})
	}
	id := t.node.ID
	t.node = nil
	e.Commit()
	e.Select(id)
	t.env.SetTool(Select)
}

func (t *shapeTool) Move(Pointer) {}

func (t *shapeTool) Cancel() {
	if t.node != nil {
		e := t.env.Editor()
		e.Delete(t.node.ID)
		e.Commit()
		t.node = nil
	}
}

func (t *shapeTool) Cursor(Pointer) pointer.Cursor { return pointer.CursorCrosshair }

// snapPoint rounds a point to whole document units.
func snapPoint(v geom.Vec) geom.Vec { return v.Round() }
