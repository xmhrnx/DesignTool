// Package fileio reads and writes .dtool design files.
package fileio

import (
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
	if len(data) > 2 && data[0] == 0x1f && data[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("open compressed file: %w", err)
		}
		if data, err = io.ReadAll(zr); err != nil {
			return nil, fmt.Errorf("decompress file: %w", err)
		}
	}
	var d model.Document
	if err := json.Unmarshal(data, &d); err != nil {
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
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Decode(data)
}
