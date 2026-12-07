package fileio

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"designtool/internal/model"
)

// Encode writes the document as indented JSON, readable by people and
// agents alike.
func Encode(d *model.Document) ([]byte, error) {
	d.Schema = model.SchemaVersion
	return json.MarshalIndent(d, "", "  ")
}

// Save writes the document to path atomically: a crash mid-write leaves
// the previous file intact.
func Save(d *model.Document, path string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".dtool-*")
	if err != nil {
		return err
	}
	// Encoded straight into the file, so a large document isn't held in
	// memory twice.
	w := bufio.NewWriterSize(tmp, 1<<20)
	d.Schema = model.SchemaVersion
	err = writeDocument(w, d)
	if err == nil {
		err = w.Flush()
	}
	if err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return fmt.Errorf("encode document: %w", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}
