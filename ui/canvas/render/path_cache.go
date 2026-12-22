package render

import (
	"container/list"
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// A vector's local outline depends only on the path data and tolerance.
// Copies of an icon can share it, and deleted nodes and their parents
// aren't kept alive by cache keys.
type pathKey struct {
	data string
	tol  float64
}

type cachedPath struct {
	key  pathKey
	path geom.Path
}

type pathCache struct {
	paths  map[pathKey]*list.Element
	recent list.List
	bytes  int
}

// Bound both the payload and map/list overhead (including malformed paths).
const (
	maxPathBytes = 32 << 20
	maxPaths     = 32768
)

func (p cachedPath) size() int {
	// A segment is a kind and three pairs of float64 coordinates, aligned.
	return len(p.key.data) + cap(p.path)*56
}

func (c *pathCache) get(n *model.Node, tol float64) geom.Path {
	if tol > 0 {
		// Round to a power of two so nearby zooms share entries.
		tol = math.Pow(2, math.Floor(math.Log2(tol)))
	}
	key := pathKey{n.PathData, tol}
	if elem := c.paths[key]; elem != nil {
		c.recent.MoveToFront(elem)
		return elem.Value.(cachedPath).path
	}
	p := Outline(n, 0)
	if tol > 0 {
		p = geom.Simplify(p, tol)
	}
	item := cachedPath{key, p}
	if item.size() > maxPathBytes {
		return p
	}
	if c.paths == nil {
		c.paths = make(map[pathKey]*list.Element)
	}
	for len(c.paths) >= maxPaths || c.bytes+item.size() > maxPathBytes {
		old := c.recent.Remove(c.recent.Back()).(cachedPath)
		delete(c.paths, old.key)
		c.bytes -= old.size()
	}
	c.paths[key] = c.recent.PushFront(item)
	c.bytes += item.size()
	return p
}
