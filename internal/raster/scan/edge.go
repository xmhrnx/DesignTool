package scan

// edge is a non-horizontal line segment stored top to bottom.
type edge struct {
	// y0 < y1 are the top and bottom of the edge.
	y0, y1 float64
	// x0 is x at y0; dxdy the change in x per unit of y.
	x0, dxdy float64
	// dir is +1 for an edge that went down in path order, -1 for up.
	dir int
}
