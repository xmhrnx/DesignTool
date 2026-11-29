package pdf

import (
	"errors"

	"designtool/internal/codegen/pdf/writer"
	"designtool/internal/model"
)

// producer names this exporter in the document information dictionary.
const producer = "designtool PDF export"

// Generate writes one page per visible node in nodes, each page sized to
// the node's world bounds (1 document unit = 1pt × Scale) and showing the
// node and its subtree as vectors.
func Generate(doc *model.Document, nodes []*model.Node, opts Options) ([]byte, error) {
	if doc == nil {
		return nil, errors.New("pdf: no document")
	}
	visible := pageNodes(nodes)
	if len(visible) == 0 {
		return nil, errors.New("pdf: no visible nodes to export")
	}
	e := newExporter(doc)
	pages := e.w.Alloc()
	kids := make(writer.Array, 0, len(visible))
	for _, n := range visible {
		ref, err := e.page(n, opts, pages)
		if err != nil {
			return nil, err
		}
		kids = append(kids, ref)
	}
	if err := e.w.Set(pages, writer.Dict{
		"Type":  writer.Name("Pages"),
		"Kids":  kids,
		"Count": writer.Int(len(kids)),
	}); err != nil {
		return nil, err
	}
	if err := e.fonts.Write(e.w); err != nil {
		return nil, err
	}
	if err := e.res.write(e.w, e.fonts.Resources()); err != nil {
		return nil, err
	}
	catalog := e.w.Add(writer.Dict{"Type": writer.Name("Catalog"), "Pages": pages})
	info := writer.Dict{"Producer": writer.String(producer)}
	if opts.Title != "" {
		info["Title"] = writer.TextString(opts.Title)
	}
	return e.w.Bytes(catalog, e.w.Add(info))
}
