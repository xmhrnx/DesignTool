package scan

import (
	"image"

	"designtool/internal/geom"

	"github.com/srwiley/rasterx"
	"golang.org/x/image/math/fixed"
)

// sink is a rasterx.Scanner that forwards the stroke outlines rasterx
// produces into a Rasterizer instead of drawing them.
type sink struct {
	r *Rasterizer
}

var _ rasterx.Scanner = (*sink)(nil)

// Start begins a new outline.
func (s *sink) Start(a fixed.Point26_6) { s.r.moveRaw(fromFixed(a)) }

// Line extends the outline.
func (s *sink) Line(b fixed.Point26_6) { s.r.lineRaw(fromFixed(b)) }

// Draw is a no-op: the Rasterizer fills later.
func (s *sink) Draw() {}

// GetPathExtent returns the bounds of the accumulated outlines.
func (s *sink) GetPathExtent() fixed.Rectangle26_6 {
	b := s.r.Bounds()
	return fixed.R(b.Min.X, b.Min.Y, b.Max.X, b.Max.Y)
}

// SetBounds is a no-op; the Rasterizer is unbounded.
func (s *sink) SetBounds(int, int) {}

// SetColor is a no-op; coverage carries no color.
func (s *sink) SetColor(any) {}

// SetWinding is a no-op; stroke outlines are always filled non-zero.
func (s *sink) SetWinding(bool) {}

// Clear is a no-op; the caller resets the Rasterizer.
func (s *sink) Clear() {}

// SetClip is a no-op; clipping happens when filling.
func (s *sink) SetClip(image.Rectangle) {}

// fromFixed converts a 26.6 point to a float vector.
func fromFixed(p fixed.Point26_6) geom.Vec {
	return geom.Vec{X: float64(p.X) / 64, Y: float64(p.Y) / 64}
}

// toFixed converts a float vector to a 26.6 point.
func toFixed(v geom.Vec) fixed.Point26_6 {
	return fixed.Point26_6{X: fixed.Int26_6(v.X * 64), Y: fixed.Int26_6(v.Y * 64)}
}
