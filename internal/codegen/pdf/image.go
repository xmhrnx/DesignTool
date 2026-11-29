package pdf

import (
	"fmt"

	"designtool/internal/codegen/pdf/pdfimage"
	"designtool/internal/codegen/pdf/writer"
)

// imageXObject is a document image written once as an image XObject.
type imageXObject struct {
	name string
	w, h int
}

// image returns the XObject for a document image, writing it on first
// use.
func (e *exporter) image(ref string) (*imageXObject, error) {
	if img, ok := e.images[ref]; ok {
		return img, nil
	}
	var data []byte
	ok := false
	if e.doc != nil {
		data, ok = e.doc.Images[ref]
	}
	if !ok {
		return nil, fmt.Errorf("image %q not found in document", ref)
	}
	enc, err := pdfimage.Encode(data)
	if err != nil {
		return nil, fmt.Errorf("image %q: %w", ref, err)
	}
	if enc.Mask != nil {
		enc.Stream.Dict["SMask"] = e.w.AddStream(enc.Mask)
	}
	xo := &imageXObject{w: enc.Width, h: enc.Height}
	xo.name = e.res.xobject(e.w.AddStream(enc.Stream), "Im")
	e.images[ref] = xo
	return xo, nil
}

// patternStream builds a tiling pattern stream from its cell operators.
func (e *exporter) patternStream(cell []byte, bbox [4]float64, step [2]float64, m [6]float64) (writer.Ref, error) {
	s, err := writer.NewFlateStream(writer.Dict{
		"Type":        writer.Name("Pattern"),
		"PatternType": writer.Int(1),
		"PaintType":   writer.Int(1),
		"TilingType":  writer.Int(1),
		"BBox":        writer.Reals(bbox[:]...),
		"XStep":       writer.Real(step[0]),
		"YStep":       writer.Real(step[1]),
		"Matrix":      writer.Reals(m[:]...),
		"Resources":   e.res.ref,
	}, cell)
	if err != nil {
		return 0, err
	}
	return e.w.AddStream(s), nil
}
