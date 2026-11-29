// Package fonts embeds the Go TrueType fonts the rasterizer uses as
// Type0 fonts with Identity-H encoding: a CIDFontType2 descendant whose
// CIDs are glyph indices, the whole TrueType program as FontFile2, glyph
// widths taken from the same metrics as the layout, and a ToUnicode CMap
// so the text can be selected and extracted.
package fonts
