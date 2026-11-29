package pdf

import "designtool/internal/model"

// Options configures Generate.
type Options struct {
	// Scale is points per document unit; 0 means 1.
	Scale float64
	// Background fills each page before drawing; nil leaves it
	// transparent.
	Background *model.Color
	// Title is stored in the document information dictionary.
	Title string
}

// scale returns the effective scale factor.
func (o Options) scale() float64 {
	if o.Scale <= 0 {
		return 1
	}
	return o.Scale
}
