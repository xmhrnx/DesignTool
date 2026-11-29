// Package textlayout places the glyphs of a text layer exactly as the
// headless rasterizer does (internal/raster/text plus the placement in
// internal/raster/textshape.go), and remembers which character each glyph
// came from so the PDF can carry real, extractable text.
package textlayout
