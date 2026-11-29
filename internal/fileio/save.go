package fileio

import (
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
	data, err := Encode(d)
	if err != nil {
		return fmt.Errorf("encode document: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".dtool-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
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
