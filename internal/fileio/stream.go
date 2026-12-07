package fileio

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"designtool/internal/model"
)

// writeDocument writes d as indented JSON, the same as MarshalIndent
// would, one top-level layer at a time: Go's encoder builds its whole
// output in memory first, and files can run to hundreds of megabytes.
func writeDocument(w io.Writer, d *model.Document) error {
	shell := *d
	shell.Pages = nil
	head, tail, err := split(&shell, "", `"pages": null`)
	if err != nil {
		return err
	}
	if _, err := w.Write(head); err != nil {
		return err
	}
	if len(d.Pages) == 0 {
		io.WriteString(w, "[]")
	} else {
		io.WriteString(w, "[\n")
		for i, p := range d.Pages {
			if i > 0 {
				io.WriteString(w, ",\n")
			}
			io.WriteString(w, "    ")
			if err := writePage(w, p); err != nil {
				return err
			}
		}
		io.WriteString(w, "\n  ]")
	}
	_, err = w.Write(tail)
	return err
}

func writePage(w io.Writer, p *model.Page) error {
	shell := *p
	shell.Children = nil
	head, tail, err := split(&shell, "    ", `"children": null`)
	if err != nil {
		return err
	}
	w.Write(head)
	if len(p.Children) == 0 {
		io.WriteString(w, "[]")
	} else {
		io.WriteString(w, "[\n")
		for i, n := range p.Children {
			if i > 0 {
				io.WriteString(w, ",\n")
			}
			data, err := json.MarshalIndent(n, "        ", "  ")
			if err != nil {
				return err
			}
			io.WriteString(w, "        ")
			if _, err := w.Write(data); err != nil {
				return err
			}
		}
		io.WriteString(w, "\n      ]")
	}
	_, err = w.Write(tail)
	return err
}

// split marshals v indented under prefix and cuts it around marker,
// where the streamed list goes.
func split(v any, prefix, marker string) (head, tail []byte, err error) {
	data, err := json.MarshalIndent(v, prefix, "  ")
	if err != nil {
		return nil, nil, err
	}
	i := bytes.Index(data, []byte(marker))
	if i < 0 {
		return nil, nil, fmt.Errorf("fileio: %s missing", marker)
	}
	key := len(marker) - len("null")
	return data[:i+key], data[i+len(marker):], nil
}
