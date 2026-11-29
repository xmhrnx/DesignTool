package raster

import "designtool/internal/model"

// maxDimension bounds the width and height of a rendered image.
const maxDimension = 16384

// Options controls a render.
type Options struct {
	// Scale is device pixels per design unit; 0 means 1.
	Scale float64
	// Background fills the image before drawing; nil is transparent.
	Background *model.Color
	// Padding is extra space, in design units, around the content.
	Padding float64
}

// scale returns the effective scale factor.
func (o Options) scale() float64 {
	if o.Scale <= 0 {
		return 1
	}
	return o.Scale
}
