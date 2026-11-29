package sketch

import (
	"strings"

	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// librarySpacing separates library symbols laid out on their page.
const librarySpacing = 40

// pages reads the pages document.json lists, in order; without a list,
// every file under pages/ is read.
func (c *converter) pages(d *wire.Document) {
	var paths []string
	for _, ref := range d.Pages {
		if ref.Ref == "" {
			c.count("%d page references without a path were skipped")
			continue
		}
		p := ref.Ref
		if !strings.HasSuffix(p, ".json") {
			p += ".json"
		}
		paths = append(paths, p)
	}
	if len(d.Pages) == 0 {
		paths = c.archive.names("pages/")
		if len(paths) > 0 {
			c.warnf("document.json lists no pages; every file under pages/ was imported")
		}
	}
	for _, p := range paths {
		var l wire.Layer
		if err := c.archive.readJSON(p, &l); err != nil {
			c.warnf("page skipped: %v", err)
			continue
		}
		c.doc.Pages = append(c.doc.Pages, c.page(&l))
	}
}

// page converts one page and its layers. The Symbols page is a normal
// page: the symbol masters on it become components.
func (c *converter) page(l *wire.Layer) *model.Page {
	p := &model.Page{ID: c.doc.NewID("page"), Name: l.Name, Background: model.DefaultCanvas, Children: []*model.Node{}}
	if p.Name == "" {
		p.Name = "Page"
	}
	for _, k := range l.Layers {
		if n := c.layer(k); n != nil {
			p.Children = append(p.Children, n)
		}
	}
	return p
}

// libraryPage puts the symbol masters copied from libraries on a page
// of their own, in a row, so instances of them can be linked.
func (c *converter) libraryPage(syms []wire.ForeignSymbol) {
	if len(syms) == 0 {
		return
	}
	p := &model.Page{ID: c.doc.NewID("page"), Name: "Library symbols", Background: model.DefaultCanvas, Children: []*model.Node{}}
	x := 0.0
	for _, s := range syms {
		if s.SymbolMaster == nil {
			c.count("%d library symbols had no master and were skipped")
			continue
		}
		n := c.layer(s.SymbolMaster)
		if n == nil {
			continue
		}
		n.Data["sketchLibrary"] = s.SourceLibraryName
		n.X, n.Y = x, 0
		x += n.W + librarySpacing
		p.Children = append(p.Children, n)
	}
	c.doc.Pages = append(c.doc.Pages, p)
}
