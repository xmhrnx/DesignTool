// Package fileio reads and writes .dtool design files.
package fileio

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"designtool/internal/model"
)

// Extension is the file extension of design files.
const Extension = ".dtool"

// Decode reads a document from JSON, gzip-compressed or not.
func Decode(data []byte) (*model.Document, error) {
	return Read(bytes.NewReader(data))
}

// Read decodes a document from r as it reads, without holding the whole
// file in memory: design files can run to hundreds of megabytes.
func Read(r io.Reader) (*model.Document, error) {
	br := bufio.NewReaderSize(r, 1<<20)
	if head, _ := br.Peek(2); len(head) == 2 && head[0] == 0x1f && head[1] == 0x8b {
		zr, err := gzip.NewReader(br)
		if err != nil {
			return nil, fmt.Errorf("open compressed file: %w", err)
		}
		defer zr.Close()
		br = bufio.NewReaderSize(zr, 1<<20)
	}
	var d model.Document
	if err := json.NewDecoder(br).Decode(&d); err != nil {
		return nil, fmt.Errorf("read design file: %w", err)
	}
	if d.Schema > model.SchemaVersion {
		return nil, fmt.Errorf("file was written by a newer version (schema %d)", d.Schema)
	}
	if len(d.Pages) == 0 {
		d.Pages = []*model.Page{{ID: d.NewID("page"), Name: "Page 1", Background: model.DefaultCanvas}}
	}
	for _, p := range d.Pages {
		if p.Children == nil {
			p.Children = []*model.Node{}
		}
	}
	d.Schema = model.SchemaVersion
	d.Reindex()
	return &d, nil
}

// Load reads a document from a file.
func Load(path string) (*model.Document, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Read(f)
}
