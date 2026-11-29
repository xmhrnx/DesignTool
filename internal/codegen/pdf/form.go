package pdf

import (
	"designtool/internal/codegen/pdf/content"
	"designtool/internal/codegen/pdf/writer"
	"designtool/internal/geom"
)

// formGroup says what kind of transparency group a form is.
type formGroup int

const (
	// groupRGB is an ordinary transparency group in DeviceRGB.
	groupRGB formGroup = iota
	// groupGray is a luminosity soft mask group in DeviceGray.
	groupGray
)

// form writes the operators in fb as a Form XObject that is a
// transparency group with bounding box bbox (in the coordinates the form
// is painted in), and returns its reference.
func (e *exporter) form(fb *content.Builder, bbox geom.Rect, g formGroup) (writer.Ref, error) {
	cs := "DeviceRGB"
	if g == groupGray {
		cs = "DeviceGray"
	}
	bbox = sanitizeBox(bbox)
	s, err := writer.NewFlateStream(writer.Dict{
		"Type":      writer.Name("XObject"),
		"Subtype":   writer.Name("Form"),
		"BBox":      writer.Reals(bbox.X, bbox.Y, bbox.X+bbox.W, bbox.Y+bbox.H),
		"Resources": e.res.ref,
		"Group": writer.Dict{
			"Type": writer.Name("Group"),
			"S":    writer.Name("Transparency"),
			"CS":   writer.Name(cs),
		},
	}, fb.Bytes())
	if err != nil {
		return 0, err
	}
	return e.w.AddStream(s), nil
}

// sanitizeBox gives degenerate boxes a minimal size.
func sanitizeBox(r geom.Rect) geom.Rect {
	if r.W < 1 {
		r.X, r.W = r.X-0.5, r.W+1
	}
	if r.H < 1 {
		r.Y, r.H = r.Y-0.5, r.H+1
	}
	return r
}
