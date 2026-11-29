// Package sketch imports .sketch files (Sketch 43 and later: a zip of
// document.json, meta.json, pages/*.json and images/*) into a design
// document.
//
// Like the Figma importer it assigns document IDs itself and relinks
// symbol instances to their masters once every page is read. Sketch
// object IDs are kept in Node.Data["sketchId"], symbol IDs in
// Node.Data["sketchSymbolId"].
package sketch

import (
	"fmt"

	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// Import converts the bytes of a .sketch file.
func Import(data []byte) (*Result, error) {
	a, err := openArchive(data)
	if err != nil {
		return nil, fmt.Errorf("sketch: %w", err)
	}
	var d wire.Document
	if err := a.readJSON("document.json", &d); err != nil {
		return nil, fmt.Errorf("sketch: %w", err)
	}
	c := newConverter(a)
	c.meta()
	c.sharedStyles(&d)
	c.pages(&d)
	c.libraryPage(d.ForeignSymbols)
	if len(c.doc.Pages) == 0 {
		c.doc.Pages = []*model.Page{{ID: c.doc.NewID("page"), Name: "Page 1", Background: model.DefaultCanvas, Children: []*model.Node{}}}
	}
	c.expandInstances()
	c.flushCounts()
	c.doc.Reindex()
	return &Result{Doc: c.doc, Warnings: c.warnings}, nil
}
