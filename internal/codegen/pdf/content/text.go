package content

import (
	"encoding/hex"

	"designtool/internal/geom"
)

// Text rendering modes (Tr).
const (
	RenderFill = 0
	RenderClip = 7
)

// TJItem is one element of a TJ array: a two-byte glyph code to show,
// or (when Glyph is negative) a position adjustment in thousandths of
// text space units, positive moving left.
type TJItem struct {
	Glyph  int
	Adjust float64
}

// BeginText starts a text object (BT).
func (b *Builder) BeginText() { b.buf.WriteString("BT\n") }

// EndText ends a text object (ET).
func (b *Builder) EndText() { b.buf.WriteString("ET\n") }

// Font selects a named font resource at a size (Tf).
func (b *Builder) Font(name string, size float64) {
	b.name(name)
	b.nums(size)
	b.buf.WriteString("Tf\n")
}

// RenderMode sets the text rendering mode (Tr).
func (b *Builder) RenderMode(mode int) {
	b.nums(float64(mode))
	b.buf.WriteString("Tr\n")
}

// TextMatrix sets the text and text line matrices (Tm).
func (b *Builder) TextMatrix(m geom.Affine) {
	b.nums(m.A, m.B, m.C, m.D, m.E, m.F)
	b.buf.WriteString("Tm\n")
}

// ShowGlyphs shows glyphs with adjustments (TJ) using two-byte codes, as
// an Identity-H encoded font expects.
func (b *Builder) ShowGlyphs(items []TJItem) {
	b.buf.WriteByte('[')
	open := false
	for _, it := range items {
		if it.Glyph >= 0 {
			if !open {
				b.buf.WriteByte('<')
				open = true
			}
			var code [2]byte
			code[0], code[1] = byte(it.Glyph>>8), byte(it.Glyph)
			var dst [4]byte
			hex.Encode(dst[:], code[:])
			b.buf.Write(dst[:])
			continue
		}
		if open {
			b.buf.WriteByte('>')
			open = false
		}
		b.buf.WriteString(formatNum(it.Adjust))
	}
	if open {
		b.buf.WriteByte('>')
	}
	b.buf.WriteString("] TJ\n")
}
