package figma

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// place sets the box, rotation and flip of n relative to its parent.
// The size and rotation come from size and relativeTransform when
// present (else they are recovered from absoluteBoundingBox and the
// rotation field); the position comes from the center of
// absoluteBoundingBox, which is the center of the rotated box.
func (c *converter) place(n *model.Node, f *wire.Node, parentWorld geom.Affine) {
	inv := parentWorld.Invert()
	bb := f.AbsoluteBoundingBox
	if n.Type == model.TypeGroup {
		if bb == nil {
			c.count("%d layers had no bounding box and were placed at 0,0")
			return
		}
		lb := inv.BoundsOf(geom.Rect{X: bb.X, Y: bb.Y, W: bb.Width, H: bb.Height})
		n.X, n.Y, n.W, n.H = lb.X, lb.Y, lb.W, lb.H
		return
	}
	var rel *geom.Affine
	rot, flip := 0.0, false
	if t := f.RelativeTransform; t != nil {
		m := geom.Affine{A: t[0][0], C: t[0][1], E: t[0][2], B: t[1][0], D: t[1][1], F: t[1][2]}
		rel = &m
		rot, flip = rotationOf(m)
	} else if f.Rotation != 0 {
		rot = -f.Rotation * 180 / math.Pi
	}
	var w, h float64
	switch {
	case f.Size != nil:
		w, h = f.Size.X, f.Size.Y
	case bb != nil:
		w, h = unrotateSize(bb.Width, bb.Height, rot)
	}
	var center geom.Vec
	switch {
	case bb != nil:
		center = inv.Apply(geom.Vec{X: bb.X + bb.Width/2, Y: bb.Y + bb.Height/2})
	case rel != nil:
		center = rel.Apply(geom.Vec{X: w / 2, Y: h / 2})
	default:
		c.count("%d layers had no bounding box and were placed at 0,0")
	}
	n.W, n.H = w, h
	n.X, n.Y = center.X-w/2, center.Y-h/2
	n.Rotation, n.FlipX = rot, flip
}

// rotationOf extracts the clockwise rotation in degrees of a transform's
// linear part and whether it mirrors.
func rotationOf(m geom.Affine) (deg float64, flip bool) {
	a, b := m.A, m.B
	if m.A*m.D-m.B*m.C < 0 {
		a, b, flip = -a, -b, true
	}
	deg = math.Atan2(b, a) * 180 / math.Pi
	if math.Abs(deg) < 1e-6 {
		deg = 0
	}
	return math.Round(deg*1e6) / 1e6, flip
}

// unrotateSize recovers the size of a box from the axis-aligned bounds
// of the box rotated by deg degrees. At 45° the system is singular and
// a square is assumed.
func unrotateSize(bw, bh, deg float64) (w, h float64) {
	if deg == 0 {
		return bw, bh
	}
	s, co := math.Sincos(deg * math.Pi / 180)
	s, co = math.Abs(s), math.Abs(co)
	det := co*co - s*s
	if math.Abs(det) < 1e-3 {
		side := bw / (co + s)
		return side, side
	}
	w = (bw*co - bh*s) / det
	h = (bh*co - bw*s) / det
	return max(0, w), max(0, h)
}
