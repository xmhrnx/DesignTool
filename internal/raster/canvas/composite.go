package canvas

// Composite draws layer src onto c with the given opacity and blend mode.
func (c *Canvas) Composite(src *Canvas, opacity float32, b Blend) {
	if c.Empty() || src.Empty() || opacity <= 0 {
		return
	}
	r := src.Rect.Intersect(c.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		s := src.Row(y)[4*(r.Min.X-src.Rect.Min.X):]
		d := c.Row(y)[4*(r.Min.X-c.Rect.Min.X):]
		for i := 0; i < 4*r.Dx(); i += 4 {
			sa := s[i+3] * opacity
			if sa <= 0 {
				continue
			}
			if b == Normal {
				k := 1 - sa
				d[i] = s[i]*opacity + d[i]*k
				d[i+1] = s[i+1]*opacity + d[i+1]*k
				d[i+2] = s[i+2]*opacity + d[i+2]*k
				d[i+3] = sa + d[i+3]*k
				continue
			}
			blendPixel(d[i:i+4:i+4], s[i:i+4:i+4], opacity, b)
		}
	}
}

// blendPixel composites one premultiplied source pixel over d with a
// separable blend mode (W3C compositing formula).
func blendPixel(d, s []float32, opacity float32, b Blend) {
	sa := s[3] * opacity
	da := d[3]
	for k := 0; k < 3; k++ {
		sc := s[k] * opacity
		dc := d[k]
		var cs, cb float32
		if sa > 0 {
			cs = sc / sa
		}
		if da > 0 {
			cb = dc / da
		}
		d[k] = sc*(1-da) + dc*(1-sa) + sa*da*b.mix(cb, cs)
	}
	d[3] = sa + da - sa*da
}
