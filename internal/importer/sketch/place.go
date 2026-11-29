package sketch

import (
	"math"

	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// place sets the box, rotation and flips of n. Sketch frames are the
// unrotated box relative to the parent group, rotated counterclockwise
// around their center; the model rotates clockwise.
func (c *converter) place(n *model.Node, l *wire.Layer) {
	if l.Frame == nil {
		c.count("%d layers had no frame and were placed at 0,0")
		return
	}
	n.X, n.Y, n.W, n.H = l.Frame.X, l.Frame.Y, l.Frame.Width, l.Frame.Height
	n.Rotation = clockwise(l.Rotation)
	n.FlipX, n.FlipY = l.IsFlippedHorizontal, l.IsFlippedVertical
}

// clockwise turns a counterclockwise angle into a clockwise one in
// (-180, 180].
func clockwise(ccw float64) float64 {
	a := math.Mod(-ccw, 360)
	switch {
	case a > 180:
		a -= 360
	case a <= -180:
		a += 360
	}
	if a == 0 {
		return 0 // no negative zero
	}
	return a
}
