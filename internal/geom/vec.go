// Package geom holds the 2D math the editor, renderer and exporters share.
package geom

import "math"

// Vec is a point or a direction in document units.
type Vec struct {
	X, Y float64
}

// V builds a Vec.
func V(x, y float64) Vec { return Vec{x, y} }

// Add returns v+o.
func (v Vec) Add(o Vec) Vec { return Vec{v.X + o.X, v.Y + o.Y} }

// Sub returns v-o.
func (v Vec) Sub(o Vec) Vec { return Vec{v.X - o.X, v.Y - o.Y} }

// Mul scales v by s.
func (v Vec) Mul(s float64) Vec { return Vec{v.X * s, v.Y * s} }

// Len is the vector's length.
func (v Vec) Len() float64 { return math.Hypot(v.X, v.Y) }

// Dist is the distance between v and o.
func (v Vec) Dist(o Vec) float64 { return v.Sub(o).Len() }

// Round snaps both coordinates to the nearest integer.
func (v Vec) Round() Vec { return Vec{math.Round(v.X), math.Round(v.Y)} }
