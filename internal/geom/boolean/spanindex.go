package boolean

import "math"

// maxBuckets caps the number of slabs of a spanIndex.
const maxBuckets = 4096

// spanIndex buckets edges by the interval they cover on one axis, so a ray
// cast along the other axis only visits edges near its coordinate.
type spanIndex struct {
	lo, scale float64
	buckets   [][]int32
}

// newSpanIndex makes an index over [lo, hi] sized for n edges.
func newSpanIndex(lo, hi float64, n int) *spanIndex {
	nb := min(maxBuckets, 2*int(math.Sqrt(float64(n)))+1)
	span := hi - lo
	if span <= 0 {
		span = 1
	}
	return &spanIndex{lo: lo, scale: float64(nb) / span, buckets: make([][]int32, nb)}
}

func (s *spanIndex) slot(v float64) int {
	i := int((v - s.lo) * s.scale)
	return max(0, min(len(s.buckets)-1, i))
}

// insert adds edge id covering [a, b], a <= b.
func (s *spanIndex) insert(id int, a, b float64) {
	for i := s.slot(a); i <= s.slot(b); i++ {
		s.buckets[i] = append(s.buckets[i], int32(id))
	}
}

// at returns every edge whose interval may contain v.
func (s *spanIndex) at(v float64) []int32 { return s.buckets[s.slot(v)] }
