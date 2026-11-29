package fonts

import (
	"math"

	"designtool/internal/codegen/pdf/writer"
	"designtool/internal/raster/text"

	"golang.org/x/image/font/sfnt"
)

// Face is one embedded font used by the document.
type Face struct {
	// Name is the font's resource name, such as F1.
	Name    string
	variant Variant
	metrics *text.Font
	ref     writer.Ref
	// glyphs maps each used glyph to the character it shows (0 if none).
	glyphs map[uint16]rune
}

// Use records that glyph gi, showing r, appears in the document.
func (f *Face) Use(gi sfnt.GlyphIndex, r rune) {
	if old, ok := f.glyphs[uint16(gi)]; ok && old != 0 {
		return
	}
	f.glyphs[uint16(gi)] = r
}

// Width returns glyph gi's advance in thousandths of the font size,
// rounded to three decimals: the value written in the W array, so text
// positioning can account for it exactly.
func (f *Face) Width(gi sfnt.GlyphIndex) float64 {
	w := f.metrics.Advance(gi) * f.metrics.Scale(1000)
	return math.Round(w*1000) / 1000
}
