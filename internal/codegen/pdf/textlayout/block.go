package textlayout

import (
	"designtool/internal/geom"
	"designtool/internal/raster/text"

	"golang.org/x/image/font/sfnt"
)

// Decoration placement as fractions of the font size; these match the
// rasterizer.
const (
	underlineOffset = 0.12
	strikeOffset    = -0.28
	decorationThick = 1.0 / 14
)

// Glyph is one glyph placed on a line.
type Glyph struct {
	// Index is the glyph in Block.Font.
	Index sfnt.GlyphIndex
	// Rune is the character the glyph shows.
	Rune rune
	// X is the pen position in box coordinates.
	X float64
	// Space marks whitespace, which the rasterizer does not draw.
	Space bool
}

// Line is one laid out line in box coordinates.
type Line struct {
	// Baseline is the y of the line's baseline.
	Baseline float64
	// Glyphs are the line's glyphs, including whitespace.
	Glyphs []Glyph
	// Bar is the underline or strikethrough rectangle, if any.
	Bar *geom.Rect
}

// Block is a text layer laid out in its node's box coordinates.
type Block struct {
	// Font is the face the text is set in, Size its size in units.
	Font *text.Font
	Size float64
	// Weight and Italic select the embedded font program.
	Weight int
	Italic bool
	// Lines holds the lines from top to bottom.
	Lines []Line
}
