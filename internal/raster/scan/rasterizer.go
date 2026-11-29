package scan

import (
	"math"

	"designtool/internal/geom"

	"github.com/srwiley/rasterx"
)

// Rasterizer accumulates path outlines in device pixels and converts them
// to coverage masks. The zero value is ready to use; reuse one Rasterizer
// (after Reset) to avoid reallocating its buffers.
type Rasterizer struct {
	edges      []edge
	start, cur geom.Vec
	open       bool
	minX, minY float64
	maxX, maxY float64
	hasBounds  bool

	// scratch reused between fills
	active    []int
	crossings []crossing
	direct    []float32
	diff      []float32

	dasher *rasterx.Dasher
	sink   *sink
}

// Reset discards every accumulated outline but keeps the buffers.
func (r *Rasterizer) Reset() {
	r.edges = r.edges[:0]
	r.open = false
	r.hasBounds = false
}

// MoveTo starts a new subpath at p, closing the current one.
func (r *Rasterizer) MoveTo(p geom.Vec) {
	r.Close()
	r.start, r.cur, r.open = p, p, true
	r.extend(p)
}

// LineTo adds a straight segment from the current point to p.
func (r *Rasterizer) LineTo(p geom.Vec) {
	if !r.open {
		r.MoveTo(r.cur)
	}
	r.addEdge(r.cur, p)
	r.cur = p
	r.extend(p)
}

// Close closes the current subpath with a straight segment to its start.
func (r *Rasterizer) Close() {
	if r.open && r.cur != r.start {
		r.addEdge(r.cur, r.start)
	}
	r.cur = r.start
	r.open = false
}

// extend grows the outline bounds to include p.
func (r *Rasterizer) extend(p geom.Vec) {
	if !r.hasBounds {
		r.minX, r.maxX, r.minY, r.maxY = p.X, p.X, p.Y, p.Y
		r.hasBounds = true
		return
	}
	r.minX, r.maxX = math.Min(r.minX, p.X), math.Max(r.maxX, p.X)
	r.minY, r.maxY = math.Min(r.minY, p.Y), math.Max(r.maxY, p.Y)
}

// addEdge records the segment a-b unless it is horizontal or degenerate.
func (r *Rasterizer) addEdge(a, b geom.Vec) {
	if a.Y == b.Y || math.IsNaN(a.X+a.Y+b.X+b.Y) {
		return
	}
	dir := 1
	if a.Y > b.Y {
		a, b, dir = b, a, -1
	}
	r.edges = append(r.edges, edge{y0: a.Y, y1: b.Y, x0: a.X, dxdy: (b.X - a.X) / (b.Y - a.Y), dir: dir})
}

// moveRaw moves the pen without closing anything. Stroke outlines from
// rasterx are sets of open polylines that only form closed loops as a
// whole, so they must not be closed piecewise.
func (r *Rasterizer) moveRaw(p geom.Vec) {
	r.Close()
	r.cur = p
	r.extend(p)
}

// lineRaw adds an edge from the pen to p without opening a subpath.
func (r *Rasterizer) lineRaw(p geom.Vec) {
	r.addEdge(r.cur, p)
	r.cur = p
	r.extend(p)
}
