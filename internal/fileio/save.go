package fileio

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"designtool/internal/model"
)

// Encode writes the document as indented JSON, readable by people and
// agents alike.
func Encode(d *model.Document) ([]byte, error) {
	doc := *d
	doc.Schema = model.SchemaVersion
	return json.MarshalIndent(&doc, "", "  ")
}

// Save writes the document to path atomically: a crash mid-write leaves
// the previous file intact.
func Save(d *model.Document, path string) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".dtool-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			if removeErr := os.Remove(tmp.Name()); removeErr != nil {
				err = errors.Join(err, fmt.Errorf("clean up temporary design: %w", removeErr))
			}
		}
	}()

	// Encoded straight into the file, so a large document isn't held in
	// memory twice.
	w := bufio.NewWriterSize(tmp, 1<<20)
	err = writeDocument(w, d)
	if err == nil {
		err = w.Flush()
	}
	if err != nil {
		err = fmt.Errorf("encode document: %w", err)
	} else {
		err = tmp.Chmod(0o644)
	}
	if closeErr := tmp.Close(); closeErr != nil {
		err = errors.Join(err, closeErr)
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
