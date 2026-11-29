package mask

// Morph grows (r > 0) or shrinks (r < 0) the covered area by |r| pixels
// with a square structuring element, returning a new mask. It is used to
// approximate shadow spread on content that has no single outline.
func (m *Mask) Morph(r int) *Mask {
	if m.Empty() || r == 0 {
		return m
	}
	grow := r > 0
	if r < 0 {
		r = -r
	}
	pad := 0
	if grow {
		pad = r
	}
	out := New(m.Rect.Inset(-pad))
	for y := m.Rect.Min.Y; y < m.Rect.Max.Y; y++ {
		copy(out.Row(y)[pad:], m.Row(y))
	}
	w, h := out.Rect.Dx(), out.Rect.Dy()
	line := make([]float32, max(w, h))
	res := make([]float32, max(w, h))
	for y := 0; y < h; y++ {
		row := out.Pix[y*w : (y+1)*w]
		copy(line, row)
		extreme(line[:w], res[:w], r, grow)
		copy(row, res[:w])
	}
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			line[y] = out.Pix[y*w+x]
		}
		extreme(line[:h], res[:h], r, grow)
		for y := 0; y < h; y++ {
			out.Pix[y*w+x] = res[y]
		}
	}
	return out
}

// extreme writes to dst the max (grow) or min of src over the window
// [i-r, i+r]; samples outside src count as zero.
func extreme(src, dst []float32, r int, grow bool) {
	n := len(src)
	for i := 0; i < n; i++ {
		lo, hi := i-r, i+r
		var v float32
		if grow {
			for j := max(0, lo); j <= min(n-1, hi); j++ {
				v = max(v, src[j])
			}
		} else {
			if lo < 0 || hi >= n {
				dst[i] = 0
				continue
			}
			v = 1
			for j := lo; j <= hi; j++ {
				v = min(v, src[j])
			}
		}
		dst[i] = v
	}
}
