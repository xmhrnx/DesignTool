package fonts

import (
	"fmt"
	"sort"

	"designtool/internal/codegen/pdf/writer"
	"designtool/internal/raster/text"
)

// Set holds the faces a document uses and writes them at the end.
type Set struct {
	faces map[Variant]*Face
}

// NewSet returns an empty set.
func NewSet() *Set { return &Set{faces: make(map[Variant]*Face)} }

// Face returns the face for a weight and slant, reserving its font
// object in w on first use. metrics must be the layout font for the same
// weight and slant.
func (s *Set) Face(w *writer.Writer, weight int, italic bool, metrics *text.Font) (*Face, error) {
	if metrics == nil {
		return nil, fmt.Errorf("pdf fonts: no metrics for weight %d", weight)
	}
	v := VariantFor(weight, italic)
	if f, ok := s.faces[v]; ok {
		return f, nil
	}
	f := &Face{
		Name:    fmt.Sprintf("F%d", int(v)+1),
		variant: v,
		metrics: metrics,
		ref:     w.Alloc(),
		glyphs:  make(map[uint16]rune),
	}
	s.faces[v] = f
	return f, nil
}

// Resources returns the Font resource dictionary entries.
func (s *Set) Resources() writer.Dict {
	d := writer.Dict{}
	for _, f := range s.faces {
		d[f.Name] = f.ref
	}
	return d
}

// Write writes every used face's font objects.
func (s *Set) Write(w *writer.Writer) error {
	vs := make([]Variant, 0, len(s.faces))
	for v := range s.faces {
		vs = append(vs, v)
	}
	sort.Slice(vs, func(i, j int) bool { return vs[i] < vs[j] })
	for _, v := range vs {
		if err := s.faces[v].write(w); err != nil {
			return err
		}
	}
	return nil
}
