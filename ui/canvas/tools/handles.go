package tools

import (
	"math"

	"gioui.org/io/pointer"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Handle is a resize handle position; bits say which edges it moves.
type Handle uint8

// Handle edges.
const (
	EdgeLeft Handle = 1 << iota
	EdgeRight
	EdgeTop
	EdgeBottom
)

// Handles lists the eight handles: corners then edge midpoints.
var Handles = []Handle{
	EdgeLeft | EdgeTop, EdgeRight | EdgeTop, EdgeRight | EdgeBottom, EdgeLeft | EdgeBottom,
	EdgeTop, EdgeRight, EdgeBottom, EdgeLeft,
}

// Corner reports whether h is a corner handle.
func (h Handle) Corner() bool { return h&(EdgeLeft|EdgeRight) != 0 && h&(EdgeTop|EdgeBottom) != 0 }

// Local returns the handle's point on a w × h box.
func (h Handle) Local(w, hh float64) geom.Vec {
	x, y := w/2, hh/2
	if h&EdgeLeft != 0 {
		x = 0
	}
	if h&EdgeRight != 0 {
		x = w
	}
	if h&EdgeTop != 0 {
		y = 0
	}
	if h&EdgeBottom != 0 {
		y = hh
	}
	return geom.Vec{X: x, Y: y}
}

// Frame is the box the selection handles sit on: a size and the
// transform from its own coordinates to the page.
type Frame struct {
	W, H float64
	M    geom.Affine
}

// SelectionFrame returns the handle box of a selection: the layer's own
// rotated box for one layer, the union of page bounds for several.
func SelectionFrame(sel []*model.Node) (Frame, bool) {
	switch len(sel) {
	case 0:
		return Frame{}, false
	case 1:
		n := sel[0]
		return Frame{W: n.W, H: n.H, M: n.WorldTransform()}, true
	}
	var b geom.Rect
	for _, n := range sel {
		b = b.Union(n.WorldBounds())
	}
	return Frame{W: b.W, H: b.H, M: geom.Translate(b.X, b.Y)}, true
}

// handleAt returns the handle under screen point s, if any.
func handleAt(f Frame, toScreen geom.Affine, s geom.Vec) (Handle, bool) {
	m := toScreen.Mul(f.M)
	sizeOK := m.BoundsOf(geom.Rect{W: f.W, H: f.H})
	small := sizeOK.W < 24 || sizeOK.H < 24
	for _, h := range Handles {
		if small && !h.Corner() {
			continue
		}
		if m.Apply(h.Local(f.W, f.H)).Dist(s) <= 7 {
			return h, true
		}
	}
	// Edges anywhere along their length resize too.
	local := m.Invert().Apply(s)
	scale := math.Hypot(m.A, m.B)
	tol := 4 / math.Max(scale, 1e-6)
	inY := local.Y > 0 && local.Y < f.H
	inX := local.X > 0 && local.X < f.W
	switch {
	case inY && math.Abs(local.X) < tol:
		return EdgeLeft, true
	case inY && math.Abs(local.X-f.W) < tol:
		return EdgeRight, true
	case inX && math.Abs(local.Y) < tol:
		return EdgeTop, true
	case inX && math.Abs(local.Y-f.H) < tol:
		return EdgeBottom, true
	}
	return 0, false
}

// rotateZoneAt reports whether s is just outside a corner, where
// dragging rotates.
func rotateZoneAt(f Frame, toScreen geom.Affine, s geom.Vec) bool {
	m := toScreen.Mul(f.M)
	for _, h := range Handles[:4] {
		d := m.Apply(h.Local(f.W, f.H)).Dist(s)
		if d > 7 && d < 20 {
			local := m.Invert().Apply(s)
			if local.X < 0 || local.Y < 0 || local.X > f.W || local.Y > f.H {
				return true
			}
		}
	}
	return false
}

// cursorFor picks a resize cursor for a handle on a frame rotated by deg.
func cursorFor(h Handle, deg float64) pointer.Cursor {
	base := map[Handle]float64{
		EdgeLeft | EdgeTop: 135, EdgeRight | EdgeBottom: 135, EdgeRight | EdgeTop: 45, EdgeLeft | EdgeBottom: 45,
		EdgeTop: 90, EdgeBottom: 90, EdgeLeft: 0, EdgeRight: 0,
	}[h]
	a := math.Mod(base-deg+360, 180)
	switch {
	case a < 22.5 || a >= 157.5:
		return pointer.CursorColResize
	case a < 67.5:
		return pointer.CursorNorthEastResize
	case a < 112.5:
		return pointer.CursorRowResize
	default:
		return pointer.CursorNorthWestResize
	}
}
