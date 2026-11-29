package tools

import (
	"math"

	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// resizeDrag resizes the selection by one handle: a single layer in its
// own rotated frame, several layers scaled inside their union.
type resizeDrag struct {
	env    Env
	frame  Frame
	handle Handle
	nodes  []*model.Node
	starts []geom.Rect // page bounds at the start, for multi-resize
	local0 geom.Rect   // single layer: its box at the start
	parent geom.Affine // single layer: page -> parent at the start
}

func newResizeDrag(env Env, sel []*model.Node, f Frame, h Handle, p Pointer) *resizeDrag {
	env.Editor().Begin("Resize")
	d := &resizeDrag{env: env, frame: f, handle: h, nodes: sel}
	for _, n := range sel {
		d.starts = append(d.starts, n.WorldBounds())
	}
	if len(sel) == 1 {
		d.local0 = sel[0].Bounds()
		d.parent = geom.Identity
		if par := sel[0].Parent(); par != nil {
			d.parent = par.WorldTransform().Invert()
		}
	}
	return d
}

// box returns the new box in the frame's own coordinates.
func (d *resizeDrag) box(p Pointer) geom.Rect {
	f := d.frame
	local := f.M.Invert().Apply(p.Doc)
	x0, y0, x1, y1 := 0.0, 0.0, f.W, f.H
	h := d.handle
	if h&EdgeLeft != 0 {
		x0 = local.X
	}
	if h&EdgeRight != 0 {
		x1 = local.X
	}
	if h&EdgeTop != 0 {
		y0 = local.Y
	}
	if h&EdgeBottom != 0 {
		y1 = local.Y
	}
	if p.Shift && f.W > 0 && f.H > 0 {
		ratio := f.W / f.H
		w, hh := x1-x0, y1-y0
		switch {
		case h.Corner():
			if math.Abs(w)/ratio > math.Abs(hh) {
				hh = math.Copysign(math.Abs(w)/ratio, hh)
			} else {
				w = math.Copysign(math.Abs(hh)*ratio, w)
			}
		case h&(EdgeLeft|EdgeRight) != 0:
			hh = math.Abs(w) / ratio
			y0 = f.H/2 - hh/2
		default:
			w = math.Abs(hh) * ratio
			x0 = f.W/2 - w/2
		}
		if h&EdgeLeft != 0 {
			x0 = x1 - w
		} else {
			x1 = x0 + w
		}
		if h&EdgeTop != 0 {
			y0 = y1 - hh
		} else {
			y1 = y0 + hh
		}
	}
	if p.Alt {
		if h&(EdgeLeft|EdgeRight) != 0 {
			cx := f.W / 2
			half := math.Max(math.Abs(x1-cx), math.Abs(x0-cx))
			if h&EdgeLeft != 0 {
				half = math.Abs(cx - x0)
			} else {
				half = math.Abs(x1 - cx)
			}
			x0, x1 = cx-half, cx+half
		}
		if h&(EdgeTop|EdgeBottom) != 0 {
			cy := f.H / 2
			half := math.Abs(y1 - cy)
			if h&EdgeTop != 0 {
				half = math.Abs(cy - y0)
			}
			y0, y1 = cy-half, cy+half
		}
	}
	r := geom.RectFromPoints(geom.Vec{X: x0, Y: y0}, geom.Vec{X: x1, Y: y1})
	r.W, r.H = math.Max(r.W, 1), math.Max(r.H, 1)
	return r
}

func (d *resizeDrag) move(p Pointer) {
	e := d.env.Editor()
	r := d.box(p)
	if len(d.nodes) == 1 {
		n := d.nodes[0]
		// The new center, mapped back into the parent; the box keeps its
		// rotation around that center.
		c := d.parent.Apply(d.frame.M.Apply(r.Center()))
		w, h := math.Round(r.W*100)/100, math.Round(r.H*100)/100
		nb := geom.Rect{X: c.X - w/2, Y: c.Y - h/2, W: w, H: h}
		if n.Rotation == 0 {
			nb.X, nb.Y = math.Round(nb.X*100)/100, math.Round(nb.Y*100)/100
		}
		e.SetBounds(n.ID, nb)
		e.Flush()
		return
	}
	sx, sy := r.W/math.Max(d.frame.W, 1e-9), r.H/math.Max(d.frame.H, 1e-9)
	origin := d.frame.M.Apply(geom.Vec{X: r.X, Y: r.Y})
	base := d.frame.M.Apply(geom.Vec{})
	for i, n := range d.nodes {
		s := d.starts[i]
		pr := geom.Rect{X: origin.X + (s.X-base.X)*sx, Y: origin.Y + (s.Y-base.Y)*sy, W: s.W * sx, H: s.H * sy}
		lo := editor.PageToLocal(n.Parent(), pr.Min())
		e.SetBounds(n.ID, geom.Rect{X: lo.X, Y: lo.Y, W: pr.W, H: pr.H})
	}
	e.Flush()
}

func (d *resizeDrag) end(Pointer) { d.env.Editor().Commit() }

func (d *resizeDrag) cancel() {
	e := d.env.Editor()
	e.Commit()
	e.Undo()
}
