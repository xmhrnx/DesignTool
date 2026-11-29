package canvas

import "image"

// NRGBA converts the canvas to a straight-alpha 8-bit image whose bounds
// start at the origin.
func (c *Canvas) NRGBA() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, c.Rect.Dx(), c.Rect.Dy()))
	for i := 0; i < len(c.Pix); i += 4 {
		a := c.Pix[i+3]
		if a <= 0 {
			continue
		}
		inv := 1 / a
		img.Pix[i] = to8(c.Pix[i] * inv)
		img.Pix[i+1] = to8(c.Pix[i+1] * inv)
		img.Pix[i+2] = to8(c.Pix[i+2] * inv)
		img.Pix[i+3] = to8(a)
	}
	return img
}

// to8 converts a [0, 1] channel to a rounded byte.
func to8(v float32) uint8 {
	switch {
	case v <= 0:
		return 0
	case v >= 1:
		return 255
	}
	return uint8(v*255 + 0.5)
}
