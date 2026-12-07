package render

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// pathCache keeps vectors' parsed (and, zoomed out, simplified) paths,
// so recording a page again after a zoom or pan doesn't parse its path
// text again. It holds up to maxCachedSegments, then starts over.
type pathCache struct {
	paths    map[pathKey]cachedPath
	segments int
}

type pathKey struct {
	node *model.Node
	tol  float64 // the simplification tolerance, 0 for the exact path
}

type cachedPath struct {
	rev  uint64
	path geom.Path
}

// maxCachedSegments bounds the cache to about 200 MB.
const maxCachedSegments = 4 << 20

// get returns n's outline simplified to tol (document units, 0 for
// exact), parsing it only when n changed.
func (c *pathCache) get(n *model.Node, tol float64) geom.Path {
	if tol > 0 {
		// Round to a power of two so nearby zooms share entries.
		tol = math.Pow(2, math.Floor(math.Log2(tol)))
	}
	k := pathKey{n, tol}
	if e, ok := c.paths[k]; ok && e.rev == n.Rev() {
		return e.path
	}
	p := Outline(n, 0)
	if tol > 0 {
		p = geom.Simplify(p, tol)
	}
	if c.paths == nil || c.segments+len(p) > maxCachedSegments {
		c.paths, c.segments = map[pathKey]cachedPath{}, 0
	}
	c.paths[k] = cachedPath{rev: n.Rev(), path: p}
	c.segments += len(p)
	return p
}
