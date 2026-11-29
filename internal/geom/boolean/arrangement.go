package boolean

// edgeKey is an undirected edge with lo before hi in pt.less order.
type edgeKey struct {
	lo, hi pt
}

// arrangement is the set of distinct edges left after splitting, each with
// the net winding contribution of every shape along lo→hi.
type arrangement struct {
	edges   []edgeKey
	contrib []int32 // len(edges)*k, row i holds edge i
	k       int
}

// newArrangement merges coincident pieces and drops edges whose
// contributions cancel out for every shape.
func newArrangement(ps []piece, k int) *arrangement {
	a := &arrangement{k: k}
	idx := make(map[edgeKey]int, len(ps))
	zeros := make([]int32, k)
	for _, p := range ps {
		if p.a == p.b {
			continue
		}
		key, s := edgeKey{p.a, p.b}, int32(1)
		if p.b.less(p.a) {
			key, s = edgeKey{p.b, p.a}, -1
		}
		i, ok := idx[key]
		if !ok {
			i = len(a.edges)
			idx[key] = i
			a.edges = append(a.edges, key)
			a.contrib = append(a.contrib, zeros...)
		}
		a.contrib[i*k+int(p.shape)] += s
	}
	a.prune()
	return a
}

// row returns the contributions of edge i.
func (a *arrangement) row(i int) []int32 { return a.contrib[i*a.k : (i+1)*a.k] }

// prune removes edges that change no shape's winding number.
func (a *arrangement) prune() {
	n := 0
	for i := range a.edges {
		keep := false
		for _, c := range a.row(i) {
			if c != 0 {
				keep = true
				break
			}
		}
		if !keep {
			continue
		}
		a.edges[n] = a.edges[i]
		copy(a.contrib[n*a.k:(n+1)*a.k], a.row(i))
		n++
	}
	a.edges = a.edges[:n]
	a.contrib = a.contrib[:n*a.k]
}
