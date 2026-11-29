package canvas

import "designtool/internal/raster/blur"

// Blur returns a copy of c blurred with a Gaussian of standard deviation
// sigma pixels, grown so nothing is cut off.
func (c *Canvas) Blur(sigma float64) *Canvas {
	if c.Empty() || sigma <= 0 {
		return c
	}
	e := blur.Extent(sigma)
	out := New(c.Rect.Inset(-e))
	for y := c.Rect.Min.Y; y < c.Rect.Max.Y; y++ {
		copy(out.Row(y)[4*e:], c.Row(y))
	}
	blur.Plane{Pix: out.Pix, W: out.Rect.Dx(), H: out.Rect.Dy(), Channels: 4}.Gaussian(sigma)
	return out
}
