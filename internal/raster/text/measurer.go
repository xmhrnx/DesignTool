package text

import (
	"math"

	"designtool/internal/autolayout"
	"designtool/internal/model"
)

// Measurer measures text with the same fonts and line breaking as the
// rasterizer, so headless layout matches rendered output. It satisfies
// autolayout.Measurer.
type Measurer struct{}

var _ autolayout.Measurer = Measurer{}

// Measure returns the size of text laid out at most maxWidth wide (0 for
// no wrapping). The width is rounded up to a whole pixel.
func (Measurer) Measure(s string, st model.TextStyle, maxWidth float64) (w, h float64) {
	l, err := New(s, st, maxWidth)
	if err != nil {
		return autolayout.Approx{}.Measure(s, st, maxWidth)
	}
	return math.Ceil(l.Width - 1e-6), l.Height
}
