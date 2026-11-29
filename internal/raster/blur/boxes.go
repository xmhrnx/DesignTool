package blur

import "math"

// passes is the number of box blurs used to approximate a Gaussian.
const passes = 3

// boxRadii returns the radii of the box blurs whose succession
// approximates a Gaussian with standard deviation sigma.
func boxRadii(sigma float64) [passes]int {
	var out [passes]int
	if sigma <= 0 {
		return out
	}
	n := float64(passes)
	wIdeal := math.Sqrt(12*sigma*sigma/n + 1)
	wl := int(math.Floor(wIdeal))
	if wl%2 == 0 {
		wl--
	}
	wu := wl + 2
	fl := float64(wl)
	mIdeal := (12*sigma*sigma - n*fl*fl - 4*n*fl - 3*n) / (-4*fl - 4)
	m := int(math.Round(mIdeal))
	for i := range out {
		w := wu
		if i < m {
			w = wl
		}
		out[i] = max(0, (w-1)/2)
	}
	return out
}

// SigmaForRadius converts a design-tool blur radius (as shown in the
// effects panel) to a Gaussian standard deviation.
func SigmaForRadius(radius float64) float64 { return radius / 2 }

// Extent is how far, in pixels, a blur of standard deviation sigma spreads
// a pixel's value.
func Extent(sigma float64) int {
	r := boxRadii(sigma)
	return r[0] + r[1] + r[2]
}
