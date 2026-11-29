package tools

import (
	"math"

	"gioui.org/io/pointer"

	"designtool/internal/geom"
	"designtool/internal/geom/pathedit"
	"designtool/internal/model"
)

// VectorEdit edits a vector layer's points: drag points or handles
// (Alt moves one handle alone), Alt-click a point to make it a corner
// or smooth, Delete removes the selected point, Escape leaves.
type VectorEdit struct {
	env      Env
	id       string
	cs       []pathedit.Contour // in the layer's own coordinates
	sel      *pathedit.Ref
	part     pathedit.Part
	dragging bool
}

// grabRadius is how close (screen pixels) a press must be to a point.
const grabRadius = 7

// NewVectorEdit starts editing the vector layer n.
func NewVectorEdit(env Env, n *model.Node) *VectorEdit {
	t := &VectorEdit{env: env, id: n.ID}
	if p, err := geom.ParsePath(n.PathData); err == nil {
		t.cs = pathedit.FromPath(p)
	}
	t.sync()
	return t
}

func (t *VectorEdit) node() *model.Node { return t.env.Editor().Node(t.id) }

// toScreen maps the layer's coordinates to the screen.
func (t *VectorEdit) toScreen(n *model.Node) geom.Affine {
	return t.env.Viewport().Transform().Mul(n.WorldTransform())
}

// hit finds the point or handle under s.
func (t *VectorEdit) hit(s geom.Vec) (*pathedit.Ref, pathedit.Part) {
	n := t.node()
	if n == nil {
		return nil, 0
	}
	m := t.toScreen(n)
	for i, c := range t.cs {
		for j, a := range c.Anchors {
			r := &pathedit.Ref{Contour: i, Anchor: j}
			if m.Apply(a.At).Dist(s) <= grabRadius {
				return r, pathedit.PartAnchor
			}
			selected := t.sel != nil && *t.sel == *r
			if selected && a.HasIn && m.Apply(a.In).Dist(s) <= grabRadius {
				return r, pathedit.PartIn
			}
			if selected && a.HasOut && m.Apply(a.Out).Dist(s) <= grabRadius {
				return r, pathedit.PartOut
			}
		}
	}
	return nil, 0
}

func (t *VectorEdit) Press(p Pointer) {
	r, part := t.hit(p.Screen)
	if r == nil {
		t.Cancel()
		t.env.SetTool(Select)
		return
	}
	t.sel, t.part = r, part
	if p.Alt && part == pathedit.PartAnchor {
		t.env.Editor().Begin("Edit path")
		pathedit.ToggleSmooth(t.cs, *r)
		t.write(true)
		t.env.Editor().Commit()
		return
	}
	t.env.Editor().Begin("Edit path")
	t.dragging = true
	t.sync()
}

func (t *VectorEdit) Drag(p Pointer) {
	n := t.node()
	if !t.dragging || t.sel == nil || n == nil {
		return
	}
	local := n.WorldTransform().Invert().Apply(snapPoint(p.Doc))
	pathedit.Move(t.cs, *t.sel, t.part, local, p.Alt)
	t.write(false)
}

func (t *VectorEdit) Release(Pointer) {
	if !t.dragging {
		return
	}
	t.dragging = false
	t.write(true)
	t.env.Editor().Commit()
}

// write stores the path in the layer; fit refits the layer's box to it.
func (t *VectorEdit) write(fit bool) {
	e := t.env.Editor()
	n := t.node()
	if n == nil {
		return
	}
	path := pathedit.ToPath(t.cs)
	e.Update(t.id, func(n *model.Node) {
		if !fit {
			n.PathData = path.String()
			return
		}
		b := path.TightBounds()
		shift := geom.Translate(-b.X, -b.Y)
		pathedit.Transform(t.cs, shift)
		n.PathData = pathedit.ToPath(t.cs).String()
		origin := n.LocalTransform().Apply(geom.Vec{X: b.X, Y: b.Y}).Sub(n.LocalTransform().Apply(geom.Vec{}))
		n.X += origin.X
		n.Y += origin.Y
		n.W, n.H = math.Max(b.W, 1), math.Max(b.H, 1)
	}, "pathData")
	e.Flush()
	t.sync()
}

// DeleteSelected removes the selected point.
func (t *VectorEdit) DeleteSelected() {
	if t.sel == nil {
		return
	}
	e := t.env.Editor()
	e.Begin("Delete point")
	t.cs = pathedit.Delete(t.cs, *t.sel)
	t.sel = nil
	if len(t.cs) == 0 {
		e.Delete(t.id)
		e.Commit()
		t.Cancel()
		t.env.SetTool(Select)
		return
	}
	t.write(true)
	e.Commit()
}

func (t *VectorEdit) Move(Pointer) {}

// Cancel leaves vector editing.
func (t *VectorEdit) Cancel() {
	f := t.env.Feedback()
	f.PenPath, f.Anchors = nil, nil
	if t.dragging {
		t.dragging = false
		t.env.Editor().Commit()
	}
}

func (t *VectorEdit) Cursor(p Pointer) pointer.Cursor {
	if r, _ := t.hit(p.Screen); r != nil {
		return pointer.CursorPointer
	}
	return pointer.CursorDefault
}

// sync shows the points and handles.
func (t *VectorEdit) sync() {
	n := t.node()
	f := t.env.Feedback()
	if n == nil {
		f.PenPath, f.Anchors = nil, nil
		return
	}
	m := n.WorldTransform()
	f.Anchors = marks(t.cs, m, t.sel)
	f.PenPath = nil
}
