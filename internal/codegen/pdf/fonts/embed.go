package fonts

import (
	"designtool/internal/codegen/pdf/writer"
)

// write writes the Type0 font into its reserved object along with its
// CIDFont, descriptor, font program and ToUnicode CMap.
func (f *Face) write(w *writer.Writer) error {
	data := f.variant.TTF()
	info, err := readProgram(data)
	if err != nil {
		return err
	}
	program, err := writer.NewFlateStream(writer.Dict{"Length1": writer.Int(len(data))}, data)
	if err != nil {
		return err
	}
	fileRef := w.AddStream(program)
	descRef := w.Add(f.descriptor(info, fileRef))
	gs := f.usedGlyphs()
	cid := w.Add(writer.Dict{
		"Type":     writer.Name("Font"),
		"Subtype":  writer.Name("CIDFontType2"),
		"BaseFont": writer.Name(info.postScriptName),
		"CIDSystemInfo": writer.Dict{
			"Registry":   writer.String("Adobe"),
			"Ordering":   writer.String("Identity"),
			"Supplement": writer.Int(0),
		},
		"FontDescriptor": descRef,
		"CIDToGIDMap":    writer.Name("Identity"),
		"DW":             writer.Int(500),
		"W":              f.widths(gs),
	})
	cmap, err := writer.NewFlateStream(writer.Dict{}, f.toUnicode(gs))
	if err != nil {
		return err
	}
	cmapRef := w.AddStream(cmap)
	return w.Set(f.ref, writer.Dict{
		"Type":            writer.Name("Font"),
		"Subtype":         writer.Name("Type0"),
		"BaseFont":        writer.Name(info.postScriptName),
		"Encoding":        writer.Name("Identity-H"),
		"DescendantFonts": writer.Array{cid},
		"ToUnicode":       cmapRef,
	})
}
