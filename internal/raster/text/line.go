package text

import "golang.org/x/image/font/sfnt"

// Glyph is one positioned glyph of a line.
type Glyph struct {
	// Index is the glyph in the layout's font.
	Index sfnt.GlyphIndex
	// X is the pen position in pixels from the start of the line.
	X float64
	// Space marks whitespace, which justification widens.
	Space bool
}

// Line is one laid out line of text.
type Line struct {
	// Glyphs are the line's glyphs, including trailing whitespace.
	Glyphs []Glyph
	// Width is the advance of the line excluding trailing whitespace.
	Width float64
	// Last marks the final line of a paragraph (not justified).
	Last bool
}
