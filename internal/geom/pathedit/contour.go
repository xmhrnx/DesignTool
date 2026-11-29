// Package pathedit turns paths into anchors with handles that people
// can edit (the pen tool, vector editing) and back.
package pathedit

import "designtool/internal/geom"

// Anchor is a point of a path with optional curve handles, in absolute
// coordinates.
type Anchor struct {
	At     geom.Vec
	In     geom.Vec // handle toward the previous anchor
	Out    geom.Vec // handle toward the next anchor
	HasIn  bool
	HasOut bool
}

// Contour is one subpath: anchors in order, closed or open.
type Contour struct {
	Anchors []Anchor
	Closed  bool
}

// Mirror sets both handles from an out handle, symmetric around At.
func (a *Anchor) Mirror(out geom.Vec) {
	a.Out, a.HasOut = out, true
	a.In, a.HasIn = a.At.Mul(2).Sub(out), true
}
