package mask

// Intersect returns m multiplied by o: coverage survives only where both
// masks cover. A nil o is treated as no clip and returns m itself.
func (m *Mask) Intersect(o *Mask) *Mask {
	if o == nil {
		return m
	}
	if m.Empty() || o.Empty() {
		return &Mask{}
	}
	out := m.Crop(o.Rect)
	for y := out.Rect.Min.Y; y < out.Rect.Max.Y; y++ {
		dst := out.Row(y)
		src := o.Row(y)[out.Rect.Min.X-o.Rect.Min.X:]
		for i := range dst {
			dst[i] *= src[i]
		}
	}
	return out
}

// Subtract removes o's coverage from m in place (m *= 1 - o).
func (m *Mask) Subtract(o *Mask) {
	if m.Empty() || o.Empty() {
		return
	}
	r := m.Rect.Intersect(o.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		dst := m.Row(y)[r.Min.X-m.Rect.Min.X : r.Max.X-m.Rect.Min.X]
		src := o.Row(y)[r.Min.X-o.Rect.Min.X:]
		for i := range dst {
			dst[i] *= 1 - src[i]
		}
	}
}

// Union returns the per-pixel maximum of m and o over their combined area.
func (m *Mask) Union(o *Mask) *Mask {
	switch {
	case o.Empty():
		return m
	case m.Empty():
		return o
	}
	out := New(m.Rect.Union(o.Rect))
	for _, src := range [2]*Mask{m, o} {
		for y := src.Rect.Min.Y; y < src.Rect.Max.Y; y++ {
			dst := out.Row(y)[src.Rect.Min.X-out.Rect.Min.X:]
			for i, v := range src.Row(y) {
				dst[i] = max(dst[i], v)
			}
		}
	}
	return out
}
