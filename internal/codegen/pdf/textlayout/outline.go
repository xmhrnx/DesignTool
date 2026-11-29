package textlayout

import (
	"designtool/internal/geom"
)

// Outlines returns the block's glyph outlines (whitespace skipped) and
// decoration bars as one path in box coordinates.
func (b *Block) Outlines() (geom.Path, error) {
	scale := b.Font.Scale(b.Size)
	var out geom.Path
	for _, ln := range b.Lines {
		for _, g := range ln.Glyphs {
			if g.Space {
				continue
			}
			o, err := b.Font.Outline(g.Index)
			if err != nil {
				return nil, err
			}
			out = append(out, o.Transform(geom.Translate(g.X, ln.Baseline).Mul(geom.Scale(scale, scale)))...)
		}
	}
	return append(out, b.Bars()...), nil
}

// Bars returns the decoration rectangles as a path in box coordinates.
func (b *Block) Bars() geom.Path {
	var out geom.Path
	for _, ln := range b.Lines {
		if ln.Bar != nil {
			out = append(out, geom.RoundRectPath(*ln.Bar, [4]float64{})...)
		}
	}
	return out
}
