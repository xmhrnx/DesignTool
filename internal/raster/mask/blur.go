package mask

import "designtool/internal/raster/blur"

// Blur returns a copy of m blurred with a Gaussian of standard deviation
// sigma pixels, grown so that nothing is cut off.
func (m *Mask) Blur(sigma float64) *Mask {
	if m.Empty() || sigma <= 0 {
		return m
	}
	e := blur.Extent(sigma)
	out := New(m.Rect.Inset(-e))
	for y := m.Rect.Min.Y; y < m.Rect.Max.Y; y++ {
		copy(out.Row(y)[e:], m.Row(y))
	}
	blur.Plane{Pix: out.Pix, W: out.Rect.Dx(), H: out.Rect.Dy(), Channels: 1}.Gaussian(sigma)
	return out
}
