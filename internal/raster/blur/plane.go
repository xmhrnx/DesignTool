package blur

// Plane is a rectangular buffer of interleaved float32 channels that can
// be blurred in place.
type Plane struct {
	// Pix holds W*H*Channels values, row by row.
	Pix []float32
	// W and H are the plane size in pixels.
	W, H int
	// Channels is the number of interleaved values per pixel.
	Channels int
}

// Gaussian blurs the plane in place with standard deviation sigma, using
// three box blurs per axis. Pixels outside the plane count as zero.
func (p Plane) Gaussian(sigma float64) {
	if sigma <= 0 || p.W == 0 || p.H == 0 {
		return
	}
	radii := boxRadii(sigma)
	rowLen := p.W * p.Channels
	tmp := make([]float32, rowLen)
	acc := make([]float32, rowLen)
	for _, r := range radii {
		if r == 0 {
			continue
		}
		for y := 0; y < p.H; y++ {
			row := p.Pix[y*rowLen : (y+1)*rowLen]
			boxRow(row, tmp[:rowLen], p.W, p.Channels, r)
		}
		p.boxColumns(r, acc)
	}
}

// boxRow box-blurs one row of n pixels with ch channels, using tmp
// (len n*ch) as scratch.
func boxRow(row, tmp []float32, n, ch, r int) {
	copy(tmp, row)
	inv := 1 / float32(2*r+1)
	for c := 0; c < ch; c++ {
		var acc float32
		for i := 0; i < r && i < n; i++ {
			acc += tmp[i*ch+c]
		}
		for i := 0; i < n; i++ {
			if j := i + r; j < n {
				acc += tmp[j*ch+c]
			}
			row[i*ch+c] = acc * inv
			if j := i - r; j >= 0 {
				acc -= tmp[j*ch+c]
			}
		}
	}
}

// boxColumns box-blurs every column at once by sliding a running sum of
// rows, which keeps memory access sequential. acc must hold one row.
func (p Plane) boxColumns(r int, acc []float32) {
	rowLen := p.W * p.Channels
	inv := 1 / float32(2*r+1)
	// The window for output row y covers source rows y-r..y+r. Source rows
	// are overwritten as outputs are produced, so keep a copy of the rows
	// that are still needed for subtraction in a ring buffer.
	ring := make([]float32, (r+1)*rowLen)
	for i := range acc {
		acc[i] = 0
	}
	for y := 0; y < r && y < p.H; y++ {
		addRow(acc, p.Pix[y*rowLen:(y+1)*rowLen], 1)
	}
	for y := 0; y < p.H; y++ {
		if j := y + r; j < p.H {
			addRow(acc, p.Pix[j*rowLen:(j+1)*rowLen], 1)
		}
		out := p.Pix[y*rowLen : (y+1)*rowLen]
		slot := ring[(y%(r+1))*rowLen : (y%(r+1)+1)*rowLen]
		copy(slot, out)
		for i, v := range acc {
			out[i] = v * inv
		}
		if j := y - r; j >= 0 {
			old := ring[(j%(r+1))*rowLen : (j%(r+1)+1)*rowLen]
			addRow(acc, old, -1)
		}
	}
}

// addRow adds sign*src to acc element-wise.
func addRow(acc, src []float32, sign float32) {
	for i, v := range src {
		acc[i] += sign * v
	}
}
