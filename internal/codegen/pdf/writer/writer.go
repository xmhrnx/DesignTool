package writer

import (
	"bytes"
	"fmt"
)

// header starts every file: the version and a binary comment marking
// the file as containing 8-bit data.
const header = "%PDF-1.7\n%\xE2\xE3\xCF\xD3\n"

// Writer collects indirect objects and writes the final file. Object
// numbers start at 1; reserve one with Alloc and fill it with Set or
// SetStream, or add a value directly with Add or AddStream.
type Writer struct {
	entries []entry
}

// New returns an empty writer.
func New() *Writer { return &Writer{} }

// Alloc reserves an object number to be filled later.
func (w *Writer) Alloc() Ref {
	w.entries = append(w.entries, entry{})
	return Ref(len(w.entries))
}

// Set fills a reserved object with a value.
func (w *Writer) Set(r Ref, o Object) error {
	e, err := w.slot(r)
	if err != nil {
		return err
	}
	*e = entry{obj: o, set: true}
	return nil
}

// SetStream fills a reserved object with a stream.
func (w *Writer) SetStream(r Ref, s *Stream) error {
	if s == nil {
		return fmt.Errorf("pdf writer: nil stream for object %d", r)
	}
	e, err := w.slot(r)
	if err != nil {
		return err
	}
	*e = entry{stream: s, set: true}
	return nil
}

// Add stores a value as a new object and returns its reference.
func (w *Writer) Add(o Object) Ref {
	w.entries = append(w.entries, entry{obj: o, set: true})
	return Ref(len(w.entries))
}

// AddStream stores a stream as a new object and returns its reference.
func (w *Writer) AddStream(s *Stream) Ref {
	w.entries = append(w.entries, entry{stream: s, set: true})
	return Ref(len(w.entries))
}

// Len returns the number of objects allocated so far.
func (w *Writer) Len() int { return len(w.entries) }

// slot returns the entry for r.
func (w *Writer) slot(r Ref) (*entry, error) {
	if r < 1 || int(r) > len(w.entries) {
		return nil, fmt.Errorf("pdf writer: object %d out of range", r)
	}
	return &w.entries[r-1], nil
}

// Bytes writes the file: header, objects, cross-reference table and a
// trailer naming root as the catalog and info (0 for none) as the
// document information dictionary. Every reserved object must be set.
func (w *Writer) Bytes(root, info Ref) ([]byte, error) {
	if _, err := w.slot(root); err != nil {
		return nil, fmt.Errorf("pdf writer: catalog: %w", err)
	}
	var b bytes.Buffer
	b.WriteString(header)
	offsets := make([]int, len(w.entries))
	for i, e := range w.entries {
		if !e.set {
			return nil, fmt.Errorf("pdf writer: object %d was reserved but never set", i+1)
		}
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n", i+1)
		if e.stream != nil {
			e.stream.writeTo(&b)
		} else {
			writeObject(&b, e.obj)
		}
		b.WriteString("\nendobj\n")
	}
	xref := b.Len()
	writeXref(&b, offsets)
	trailer := Dict{"Size": Int(len(w.entries) + 1), "Root": root}
	if info > 0 {
		if _, err := w.slot(info); err != nil {
			return nil, fmt.Errorf("pdf writer: info: %w", err)
		}
		trailer["Info"] = info
	}
	b.WriteString("trailer\n")
	trailer.WritePDF(&b)
	fmt.Fprintf(&b, "\nstartxref\n%d\n%%%%EOF\n", xref)
	return b.Bytes(), nil
}
