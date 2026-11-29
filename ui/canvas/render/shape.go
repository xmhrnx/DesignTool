package render

import (
	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/shape"
)

// Outline returns a layer's shape in its own coordinates, grown by d.
func Outline(n *model.Node, d float64) geom.Path { return shape.Outline(n, d) }

// IsOpenPath reports whether a layer's outline is an open line.
func IsOpenPath(n *model.Node) bool { return shape.IsOpenPath(n) }
