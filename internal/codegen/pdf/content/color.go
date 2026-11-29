package content

import "designtool/internal/codegen/pdf/writer"

// formatNum formats one number in PDF syntax.
func formatNum(v float64) string { return writer.FormatReal(v) }

// FillRGB sets the nonstroking color in DeviceRGB (rg).
func (b *Builder) FillRGB(r, g, bl float64) {
	b.nums(clamp01(r), clamp01(g), clamp01(bl))
	b.buf.WriteString("rg\n")
}

// StrokeRGB sets the stroking color in DeviceRGB (RG).
func (b *Builder) StrokeRGB(r, g, bl float64) {
	b.nums(clamp01(r), clamp01(g), clamp01(bl))
	b.buf.WriteString("RG\n")
}

// FillPattern selects a named pattern as the nonstroking color
// (/Pattern cs /P scn).
func (b *Builder) FillPattern(name string) {
	b.buf.WriteString("/Pattern cs ")
	b.name(name)
	b.buf.WriteString("scn\n")
}

// StrokePattern selects a named pattern as the stroking color
// (/Pattern CS /P SCN).
func (b *Builder) StrokePattern(name string) {
	b.buf.WriteString("/Pattern CS ")
	b.name(name)
	b.buf.WriteString("SCN\n")
}

// clamp01 limits v to [0, 1].
func clamp01(v float64) float64 { return max(0, min(1, v)) }
