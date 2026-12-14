// Package ingest brings outside files into the editor: it opens design
// files as documents and imports SVG, Figma JSON and images into the
// current page.
package ingest

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"designtool/internal/fileio"
	"designtool/internal/importer"
	"designtool/internal/importer/figma"
	"designtool/internal/importer/sketch"
	"designtool/internal/importer/svg"
	"designtool/internal/model"
)

// Result is a document read from a file, with import warnings.
type Result struct {
	Doc      *model.Document
	Native   bool // a .dtool file, which can be saved back in place
	Warnings []string
}

// Open reads a .dtool, Figma JSON, Sketch or SVG file as a document.
func Open(path string) (*Result, error) {
	head, err := readHead(path)
	if err != nil {
		return nil, err
	}

	if importer.Detect(path, head) == importer.KindDtool {
		// Native files are decoded as they're read, never held whole.
		d, err := fileio.Load(path)
		if err != nil {
			return nil, err
		}
		return &Result{Doc: d, Native: true}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return OpenData(path, data)
}

// OpenData decodes a file picker result with no local path.
func OpenData(path string, data []byte) (*Result, error) {
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	switch importer.Detect(path, data) {
	case importer.KindDtool:
		d, err := fileio.Decode(data)
		if err != nil {
			return nil, err
		}
		return &Result{Doc: d, Native: true}, nil
	case importer.KindFigma:
		r, err := figma.Import(data)
		if err != nil {
			return nil, err
		}
		if r.Doc.Name == "" {
			r.Doc.Name = name
		}
		return &Result{Doc: r.Doc, Warnings: r.Warnings}, nil
	case importer.KindSketch:
		r, err := sketch.Import(data)
		if err != nil {
			return nil, err
		}
		if r.Doc.Name == "" {
			r.Doc.Name = name
		}
		return &Result{Doc: r.Doc, Warnings: r.Warnings}, nil
	case importer.KindSVG:
		r, err := svg.Import(data)
		if err != nil {
			return nil, err
		}
		d := model.NewDocument(name)
		d.Images = r.Images
		assignIDs(d, r.Root)
		d.Pages[0].Children = []*model.Node{r.Root}
		d.Reindex()
		return &Result{Doc: d, Warnings: r.Warnings}, nil
	}
	return nil, fmt.Errorf("%s: not a design file this app can open", filepath.Base(path))
}

func assignIDs(d *model.Document, n *model.Node) {
	model.Walk(n, func(c *model.Node) bool {
		if c.ID == "" {
			c.ID = d.NewID("node")
		}
		return true
	})
}

// readHead returns the start of a file, enough to tell its format.
func readHead(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, 64<<10)
	n, err := io.ReadFull(f, buf)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return nil, err
	}
	return buf[:n], nil
}
