package canvas

import (
	"designtool/internal/raster/mask"
	"designtool/internal/raster/paint"
)

// FillMask paints sh through coverage mask m (scaled by opacity) using
// source-over compositing.
func (c *Canvas) FillMask(m *mask.Mask, sh paint.Shader, opacity float32) {
	if m.Empty() || c.Empty() || sh == nil || opacity <= 0 {
		return
	}
	r := m.Rect.Intersect(c.Rect)
	if r.Empty() {
		return
	}
	solid, isSolid := sh.(paint.Solid)
	buf := c.shadeBuf(r.Dx())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		cov := m.Row(y)[r.Min.X-m.Rect.Min.X:]
		dst := c.Row(y)[4*(r.Min.X-c.Rect.Min.X):]
		if !isSolid {
			sh.Shade(r.Min.X, y, buf)
		}
		for i := range buf {
			a := cov[i] * opacity
			if a <= 0 {
				continue
			}
			s := solid.C
			if !isSolid {
				s = buf[i]
			}
			d := dst[4*i : 4*i+4 : 4*i+4]
			k := 1 - s[3]*a
			d[0] = s[0]*a + d[0]*k
			d[1] = s[1]*a + d[1]*k
			d[2] = s[2]*a + d[2]*k
			d[3] = s[3]*a + d[3]*k
		}
	}
}

// Paste replaces the pixels of c by those of src in proportion to the
// coverage of m: dst = dst*(1-m) + src*m.
func (c *Canvas) Paste(src *Canvas, m *mask.Mask) {
	if m.Empty() || c.Empty() || src.Empty() {
		return
	}
	r := m.Rect.Intersect(c.Rect).Intersect(src.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		cov := m.Row(y)[r.Min.X-m.Rect.Min.X:]
		dst := c.Row(y)[4*(r.Min.X-c.Rect.Min.X):]
		s := src.Row(y)[4*(r.Min.X-src.Rect.Min.X):]
		for i := 0; i < r.Dx(); i++ {
			a := cov[i]
			if a <= 0 {
				continue
			}
			for k := 4 * i; k < 4*i+4; k++ {
				dst[k] += (s[k] - dst[k]) * a
			}
		}
	}
}

// MaskBy multiplies every pixel of c by the coverage of m in place;
// pixels outside m become transparent.
func (c *Canvas) MaskBy(m *mask.Mask) {
	if c.Empty() {
		return
	}
	for y := c.Rect.Min.Y; y < c.Rect.Max.Y; y++ {
		row := c.Row(y)
		for i := 0; i < c.Rect.Dx(); i++ {
			a := m.At(c.Rect.Min.X+i, y)
			for k := 4 * i; k < 4*i+4; k++ {
				row[k] *= a
			}
		}
	}
}

// Alpha returns the alpha channel of c as a mask.
func (c *Canvas) Alpha() *mask.Mask {
	if c.Empty() {
		return &mask.Mask{}
	}
	m := mask.New(c.Rect)
	for i := range m.Pix {
		m.Pix[i] = c.Pix[4*i+3]
	}
	return m
}
