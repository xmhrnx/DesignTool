package writer

import (
	"bytes"
	"compress/zlib"
	"fmt"
)

// Stream is a PDF stream: a dictionary and its (already encoded) data.
// Length is filled in when the stream is written.
type Stream struct {
	Dict Dict
	Data []byte
}

// NewStream returns an unfiltered stream.
func NewStream(d Dict, data []byte) *Stream {
	if d == nil {
		d = Dict{}
	}
	return &Stream{Dict: d, Data: data}
}

// NewFlateStream compresses data with zlib and returns a stream with the
// FlateDecode filter.
func NewFlateStream(d Dict, data []byte) (*Stream, error) {
	var buf bytes.Buffer
	zw, err := zlib.NewWriterLevel(&buf, zlib.BestCompression)
	if err != nil {
		return nil, fmt.Errorf("pdf flate: %w", err)
	}
	if _, err := zw.Write(data); err != nil {
		return nil, fmt.Errorf("pdf flate: %w", err)
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("pdf flate: %w", err)
	}
	s := NewStream(d, buf.Bytes())
	s.Dict["Filter"] = Name("FlateDecode")
	return s, nil
}

// writeTo writes the dictionary with its Length and the data between
// stream and endstream keywords.
func (s *Stream) writeTo(b *bytes.Buffer) {
	d := make(Dict, len(s.Dict)+1)
	for k, v := range s.Dict {
		d[k] = v
	}
	d["Length"] = Int(len(s.Data))
	d.WritePDF(b)
	b.WriteString("\nstream\n")
	b.Write(s.Data)
	b.WriteString("\nendstream")
}
