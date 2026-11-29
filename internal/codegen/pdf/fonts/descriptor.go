package fonts

import (
	"fmt"
	"strings"

	"designtool/internal/codegen/pdf/writer"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Font descriptor flags.
const (
	flagNonsymbolic = 1 << 5
	flagItalic      = 1 << 6
)

// Stem widths guessed for the descriptor (the fonts do not record them).
const (
	stemRegular = 80
	stemBold    = 140
)

// programInfo is what the descriptor needs from the font program.
type programInfo struct {
	postScriptName string
	// Metrics in thousandths of an em.
	bbox                       [4]float64
	ascent, descent, capHeight float64
	italicAngle                float64
}

// readProgram parses a TrueType program for its name and metrics.
func readProgram(data []byte) (programInfo, error) {
	var info programInfo
	f, err := sfnt.Parse(data)
	if err != nil {
		return info, fmt.Errorf("pdf fonts: parse: %w", err)
	}
	var buf sfnt.Buffer
	upem := float64(f.UnitsPerEm())
	ppem := fixed.Int26_6(f.UnitsPerEm()) << 6
	k := 1000 / upem
	name, err := f.Name(&buf, sfnt.NameIDPostScript)
	if err != nil || name == "" {
		name, err = f.Name(&buf, sfnt.NameIDFull)
		if err != nil {
			return info, fmt.Errorf("pdf fonts: name: %w", err)
		}
	}
	info.postScriptName = sanitizeName(name)
	m, err := f.Metrics(&buf, ppem, font.HintingNone)
	if err != nil {
		return info, fmt.Errorf("pdf fonts: metrics: %w", err)
	}
	info.ascent = float64(m.Ascent) / 64 * k
	info.descent = -float64(m.Descent) / 64 * k
	info.capHeight = float64(m.CapHeight) / 64 * k
	b, err := f.Bounds(&buf, ppem, font.HintingNone)
	if err != nil {
		return info, fmt.Errorf("pdf fonts: bounds: %w", err)
	}
	// sfnt bounds have y pointing down; PDF's point up.
	info.bbox = [4]float64{
		float64(b.Min.X) / 64 * k, -float64(b.Max.Y) / 64 * k,
		float64(b.Max.X) / 64 * k, -float64(b.Min.Y) / 64 * k,
	}
	if pt := f.PostTable(); pt != nil {
		info.italicAngle = pt.ItalicAngle
	}
	return info, nil
}

// descriptor builds the FontDescriptor dictionary.
func (f *Face) descriptor(info programInfo, file writer.Ref) writer.Dict {
	flags := flagNonsymbolic
	if f.variant.IsItalic() {
		flags |= flagItalic
	}
	stem := stemRegular
	if f.variant.IsBold() {
		stem = stemBold
	}
	return writer.Dict{
		"Type":        writer.Name("FontDescriptor"),
		"FontName":    writer.Name(info.postScriptName),
		"Flags":       writer.Int(flags),
		"FontBBox":    writer.Reals(info.bbox[:]...),
		"ItalicAngle": writer.Real(info.italicAngle),
		"Ascent":      writer.Real(info.ascent),
		"Descent":     writer.Real(info.descent),
		"CapHeight":   writer.Real(info.capHeight),
		"StemV":       writer.Int(stem),
		"FontFile2":   file,
	}
}

// sanitizeName keeps the characters allowed in a PostScript font name.
func sanitizeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r > ' ' && r < 0x7f && !strings.ContainsRune("()<>[]{}/%#", r) {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "GoFont"
	}
	return b.String()
}
