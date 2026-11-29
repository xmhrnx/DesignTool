// Package viewport maps document coordinates to the canvas on screen.
package viewport

import (
	"math"

	"designtool/internal/geom"
)

// Zoom limits.
const (
	MinZoom = 0.02
	MaxZoom = 256
)

// Viewport is the canvas camera. Zoom is screen dp per document unit
// (1 is 100%); Pan is where the document origin sits on screen, in
// pixels; PxPerDp is the display density.
type Viewport struct {
	Zoom    float64
	Pan     geom.Vec
	PxPerDp float64
	Size    geom.Vec // canvas size in pixels
}

// New returns a viewport at 100%.
func New() *Viewport { return &Viewport{Zoom: 1, PxPerDp: 1} }

// Scale is screen pixels per document unit.
func (v *Viewport) Scale() float64 { return v.Zoom * v.PxPerDp }

// ToScreen maps a document point to screen pixels.
func (v *Viewport) ToScreen(p geom.Vec) geom.Vec { return p.Mul(v.Scale()).Add(v.Pan) }

// ToDoc maps screen pixels to a document point.
func (v *Viewport) ToDoc(p geom.Vec) geom.Vec { return p.Sub(v.Pan).Mul(1 / v.Scale()) }

// Transform is the document-to-screen transform.
func (v *Viewport) Transform() geom.Affine {
	s := v.Scale()
	return geom.Affine{A: s, D: s, E: v.Pan.X, F: v.Pan.Y}
}

// Visible is the part of the document on screen.
func (v *Viewport) Visible() geom.Rect {
	a, b := v.ToDoc(geom.Vec{}), v.ToDoc(v.Size)
	return geom.RectFromPoints(a, b)
}

// ZoomAt zooms to z keeping the document point under screen point p still.
func (v *Viewport) ZoomAt(z float64, p geom.Vec) {
	z = math.Max(MinZoom, math.Min(MaxZoom, z))
	doc := v.ToDoc(p)
	v.Zoom = z
	v.Pan = p.Sub(doc.Mul(v.Scale()))
}

// Fit frames r in the viewport with a margin in pixels, never zooming
// past maxZoom.
func (v *Viewport) Fit(r geom.Rect, margin, maxZoom float64) {
	if r.W <= 0 && r.H <= 0 || v.Size.X <= 0 {
		return
	}
	availW := math.Max(1, v.Size.X-2*margin) / v.PxPerDp
	availH := math.Max(1, v.Size.Y-2*margin) / v.PxPerDp
	z := maxZoom
	if r.W > 0 {
		z = math.Min(z, availW/r.W)
	}
	if r.H > 0 {
		z = math.Min(z, availH/r.H)
	}
	v.Zoom = math.Max(MinZoom, math.Min(MaxZoom, z))
	c := r.Center().Mul(v.Scale())
	v.Pan = v.Size.Mul(0.5).Sub(c)
}

// Steps are the zoom levels zoom in/out move between.
var Steps = []float64{0.02, 0.05, 0.1, 0.125, 0.25, 0.33, 0.5, 0.67, 1, 1.5, 2, 3, 4, 6, 8, 12, 16, 24, 32, 64, 128, 256}

// StepIn returns the next zoom level up.
func StepIn(z float64) float64 {
	for _, s := range Steps {
		if s > z*1.01 {
			return s
		}
	}
	return MaxZoom
}

// StepOut returns the next zoom level down.
func StepOut(z float64) float64 {
	for i := len(Steps) - 1; i >= 0; i-- {
		if Steps[i] < z*0.99 {
			return Steps[i]
		}
	}
	return MinZoom
}
