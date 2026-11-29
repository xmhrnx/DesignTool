package raster

import "designtool/internal/geom"

// part is one outline of a shape placed in the node's box coordinates.
type part struct {
	path geom.Path
	m    geom.Affine
}
