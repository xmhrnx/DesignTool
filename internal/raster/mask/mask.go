// Package mask holds anti-aliased coverage masks and the boolean-style
// operations the renderer combines them with (clip, subtract, union,
// blur, grow and shrink).
package mask

import "image"

// Mask is a coverage mask in device pixels: Pix holds one value in [0, 1]
// per pixel of Rect, row by row. Pixels outside Rect have zero coverage.
type Mask struct {
	// Rect is the device-space area the mask covers.
	Rect image.Rectangle
	// Pix holds Rect.Dx()*Rect.Dy() coverage values.
	Pix []float32
}

// New returns an empty (all zero) mask covering r.
func New(r image.Rectangle) *Mask {
	if r.Empty() {
		return &Mask{}
	}
	return &Mask{Rect: r, Pix: make([]float32, r.Dx()*r.Dy())}
}

// Full returns a mask covering r with full coverage.
func Full(r image.Rectangle) *Mask {
	m := New(r)
	for i := range m.Pix {
		m.Pix[i] = 1
	}
	return m
}

// Empty reports whether the mask covers no pixels.
func (m *Mask) Empty() bool { return m == nil || m.Rect.Empty() }

// Row returns the coverage values of row y (device space), which must lie
// inside Rect.
func (m *Mask) Row(y int) []float32 {
	w := m.Rect.Dx()
	i := (y - m.Rect.Min.Y) * w
	return m.Pix[i : i+w]
}

// At returns the coverage at device pixel (x, y).
func (m *Mask) At(x, y int) float32 {
	if m.Empty() || !(image.Point{x, y}).In(m.Rect) {
		return 0
	}
	return m.Pix[(y-m.Rect.Min.Y)*m.Rect.Dx()+x-m.Rect.Min.X]
}

// Clone returns a deep copy of the mask.
func (m *Mask) Clone() *Mask {
	if m.Empty() {
		return &Mask{}
	}
	return &Mask{Rect: m.Rect, Pix: append([]float32(nil), m.Pix...)}
}

// Translate moves the mask by (dx, dy) pixels in place.
func (m *Mask) Translate(dx, dy int) {
	m.Rect = m.Rect.Add(image.Pt(dx, dy))
}

// Scale multiplies every coverage value by f in place.
func (m *Mask) Scale(f float32) {
	for i := range m.Pix {
		m.Pix[i] *= f
	}
}

// Crop returns the part of the mask inside r (sharing nothing with m).
func (m *Mask) Crop(r image.Rectangle) *Mask {
	if m.Empty() {
		return &Mask{}
	}
	r = r.Intersect(m.Rect)
	out := New(r)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		src := m.Row(y)[r.Min.X-m.Rect.Min.X : r.Max.X-m.Rect.Min.X]
		copy(out.Row(y), src)
	}
	return out
}
