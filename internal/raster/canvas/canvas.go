// Package canvas holds premultiplied float32 RGBA pixel buffers and the
// compositing operations used by the renderer: painting a shader through
// a coverage mask, compositing offscreen layers with opacity and blend
// modes, blurring, and conversion to image.NRGBA.
package canvas

import (
	"image"

	"designtool/internal/raster/paint"
)

// Canvas is a premultiplied RGBA image covering Rect in device pixels.
type Canvas struct {
	// Rect is the device-space area of the canvas.
	Rect image.Rectangle
	// Pix holds 4 values (r, g, b, a premultiplied) per pixel, row by row.
	Pix []float32

	span []paint.Color // scratch for shaders
}

// New returns a transparent canvas covering r.
func New(r image.Rectangle) *Canvas {
	if r.Empty() {
		return &Canvas{}
	}
	return &Canvas{Rect: r, Pix: make([]float32, 4*r.Dx()*r.Dy())}
}

// Empty reports whether the canvas has no pixels.
func (c *Canvas) Empty() bool { return c == nil || c.Rect.Empty() }

// Row returns the 4*Dx values of device row y, which must be inside Rect.
func (c *Canvas) Row(y int) []float32 {
	w := 4 * c.Rect.Dx()
	i := (y - c.Rect.Min.Y) * w
	return c.Pix[i : i+w]
}

// At returns the premultiplied color of device pixel (x, y).
func (c *Canvas) At(x, y int) paint.Color {
	if c.Empty() || !(image.Point{x, y}).In(c.Rect) {
		return paint.Color{}
	}
	i := 4 * ((y-c.Rect.Min.Y)*c.Rect.Dx() + x - c.Rect.Min.X)
	return paint.Color{c.Pix[i], c.Pix[i+1], c.Pix[i+2], c.Pix[i+3]}
}

// Fill sets every pixel to the premultiplied color col.
func (c *Canvas) Fill(col paint.Color) {
	for i := 0; i < len(c.Pix); i += 4 {
		copy(c.Pix[i:i+4], col[:])
	}
}

// Crop returns a copy of the part of c inside r.
func (c *Canvas) Crop(r image.Rectangle) *Canvas {
	r = r.Intersect(c.Rect)
	out := New(r)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		copy(out.Row(y), c.Row(y)[4*(r.Min.X-c.Rect.Min.X):4*(r.Max.X-c.Rect.Min.X)])
	}
	return out
}

// shadeBuf returns the scratch span buffer with n elements.
func (c *Canvas) shadeBuf(n int) []paint.Color {
	if cap(c.span) < n {
		c.span = make([]paint.Color, n)
	}
	return c.span[:n]
}
