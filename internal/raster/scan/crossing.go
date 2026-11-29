package scan

// crossing is where a sample scanline meets an edge.
type crossing struct {
	x   float64
	dir int
}

// sortCrossings sorts by x with an insertion sort, which is fastest for
// the handful of crossings a scanline usually has.
func sortCrossings(c []crossing) {
	for i := 1; i < len(c); i++ {
		v := c[i]
		j := i - 1
		for j >= 0 && c[j].x > v.x {
			c[j+1] = c[j]
			j--
		}
		c[j+1] = v
	}
}
