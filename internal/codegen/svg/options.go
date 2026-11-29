package svg

// Options configures Generate.
type Options struct {
	// Padding is extra space around the layers' bounds, in px.
	Padding float64
	// Scale multiplies the width and height attributes (1 when 0); the
	// viewBox stays in design units.
	Scale float64
}
