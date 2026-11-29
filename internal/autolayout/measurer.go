// Package autolayout sizes and places the children of auto layout
// frames, fits groups to their content and applies resize constraints.
package autolayout

import (
	"math"
	"strings"
	"unicode/utf8"

	"designtool/internal/model"
)

// Measurer measures text; the UI supplies one backed by its shaper.
type Measurer interface {
	// Measure returns the size of text laid out at most maxWidth wide
	// (0 for no wrapping).
	Measure(text string, st model.TextStyle, maxWidth float64) (w, h float64)
}

// Approx is a font-free measurer for headless use: an average glyph is
// 0.55 em wide.
type Approx struct{}

// Measure estimates the size of text.
func (Approx) Measure(text string, st model.TextStyle, maxWidth float64) (float64, float64) {
	size := st.EffectiveSize()
	adv := size*0.55 + st.LetterSpacing
	lh := st.EffectiveLineHeight()
	lines := strings.Split(text, "\n")
	w, n := 0.0, 0
	for _, l := range lines {
		lw := float64(utf8.RuneCountInString(l)) * adv
		if maxWidth > 0 && lw > maxWidth {
			n += int(math.Ceil(lw / maxWidth))
			lw = maxWidth
		} else {
			n++
		}
		w = math.Max(w, lw)
	}
	return math.Ceil(w), float64(max(1, n)) * lh
}
