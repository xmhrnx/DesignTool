package fonts

import (
	"sort"

	"designtool/internal/codegen/pdf/writer"

	"golang.org/x/image/font/sfnt"
)

// usedGlyphs returns the used glyph indices in ascending order.
func (f *Face) usedGlyphs() []uint16 {
	gs := make([]uint16, 0, len(f.glyphs))
	for g := range f.glyphs {
		gs = append(gs, g)
	}
	sort.Slice(gs, func(i, j int) bool { return gs[i] < gs[j] })
	return gs
}

// widths builds the CIDFont W array for the used glyphs, grouping runs
// of consecutive glyph indices as "first [w1 w2 ...]".
func (f *Face) widths(gs []uint16) writer.Array {
	var out writer.Array
	for i := 0; i < len(gs); {
		j := i
		run := writer.Array{writer.Real(f.Width(sfnt.GlyphIndex(gs[i])))}
		for j+1 < len(gs) && gs[j+1] == gs[j]+1 {
			j++
			run = append(run, writer.Real(f.Width(sfnt.GlyphIndex(gs[j]))))
		}
		out = append(out, writer.Int(gs[i]), run)
		i = j + 1
	}
	return out
}
