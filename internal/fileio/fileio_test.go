package fileio

import (
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"designtool/internal/model"
)

func TestDecodeInvalidDocument(t *testing.T) {
	for _, data := range []string{
		"null", "{} {}", "{} garbage",
		`{"pages":[null]}`,
		`{"pages":[{"children":[{"children":[null]}]}]}`,
		`{"variableCollections":[null]}`,
		`{"variables":[null]}`,
		`{"styles":[null]}`,
		`{"comments":[null]}`,
		`{"versions":[null]}`,
	} {
		if _, err := Decode([]byte(data)); err == nil {
			t.Errorf("accepted invalid document %s", data)
		}
	}
}

func TestDecodeChecksGzipChecksum(t *testing.T) {
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	if _, err := z.Write([]byte("{ }\n")); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	if _, err := Decode(data); err != nil {
		t.Fatal(err)
	}
	data[len(data)-8] ^= 1 // Corrupt the CRC, leaving the JSON intact.
	if _, err := Decode(data); !errors.Is(err, gzip.ErrChecksum) {
		t.Fatalf("expected a checksum failure, got %v", err)
	}
}

func TestSaveRemovesTempOnRenameFailure(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "occupied")
	if err := os.Mkdir(dest, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Save(model.NewDocument("Design"), dest); err == nil {
		t.Fatal("replaced a directory with a document")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || !entries[0].IsDir() || entries[0].Name() != "occupied" {
		t.Fatalf("unexpected contents after failed save: %v", entries)
	}
}
