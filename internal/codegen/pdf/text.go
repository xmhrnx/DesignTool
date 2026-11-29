package pdf

import (
	"math"

	"designtool/internal/codegen/pdf/content"
	"designtool/internal/codegen/pdf/textlayout"
	"designtool/internal/geom"
)

// minAdjust is the smallest pen correction worth writing, in units.
const minAdjust = 1e-4

// showText writes a text object showing every glyph of the block at its
// laid out position in render mode mode. Glyphs are positioned with TJ
// adjustments computed from the same widths the font's W array holds, so
// kerning, letter spacing and justification match the layout exactly.
func (e *exporter) showText(b *content.Builder, block *textlayout.Block, mode int) error {
	face, err := e.fonts.Face(e.w, block.Weight, block.Italic, block.Font)
	if err != nil {
		return err
	}
	size := block.Size
	b.BeginText()
	b.Font(face.Name, size)
	if mode != content.RenderFill {
		b.RenderMode(mode)
	}
	for _, ln := range block.Lines {
		if len(ln.Glyphs) == 0 {
			continue
		}
		// Text space has y up; flip it back to the box's y-down space.
		b.TextMatrix(geom.Affine{A: 1, D: -1, E: ln.Glyphs[0].X, F: ln.Baseline})
		items := make([]content.TJItem, 0, len(ln.Glyphs)*2)
		pen := ln.Glyphs[0].X
		for _, g := range ln.Glyphs {
			if d := g.X - pen; math.Abs(d) > minAdjust {
				items = append(items, content.TJItem{Glyph: -1, Adjust: -d * 1000 / size})
			}
			face.Use(g.Index, g.Rune)
			items = append(items, content.TJItem{Glyph: int(g.Index)})
			pen = g.X + face.Width(g.Index)*size/1000
		}
		b.ShowGlyphs(items)
	}
	b.EndText()
	return nil
}
