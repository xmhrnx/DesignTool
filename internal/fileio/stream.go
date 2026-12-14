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
	shell.Schema = model.SchemaVersion
	shell.Pages = nil
	head, tail, err := split(&shell, "", `"pages": null`)
	if err != nil {
		return err
	}
	return writeList(w, head, tail, "  ", d.Pages, writePage)
}

func writePage(w io.Writer, p *model.Page) error {
	shell := *p
	shell.Children = nil
	head, tail, err := split(&shell, "    ", `"children": null`)
	if err != nil {
		return err
	}
	return writeList(w, head, tail, "      ", p.Children, writeLayer)
}

func writeLayer(w io.Writer, n *model.Node) error {
	data, err := json.MarshalIndent(n, "        ", "  ")
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func writeList[T any](w io.Writer, head, tail []byte, indent string, items []T, write func(io.Writer, T) error) error {
	if _, err := w.Write(head); err != nil {
		return err
	}
	if _, err := io.WriteString(w, "["); err != nil {
		return err
	}
	sep := "\n" + indent + "  "
	for i, item := range items {
		if _, err := io.WriteString(w, sep); err != nil {
			return err
		}
		if err := write(w, item); err != nil {
			return err
		}
		if i == 0 {
			sep = "," + sep
		}
	}
	if len(items) > 0 {
		if _, err := io.WriteString(w, "\n"+indent); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(w, "]"); err != nil {
		return err
	}
	_, err := w.Write(tail)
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
