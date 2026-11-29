// Package figma imports the JSON returned by Figma's REST API, either a
// whole file (GET /v1/files/:key) or selected nodes
// (GET /v1/files/:key/nodes), into a design document.
//
// Unlike the SVG importer it assigns document IDs itself, so that
// component, prototype and instance-child references can be relinked.
// Figma node IDs are kept in Node.Data["figmaId"].
package figma

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"designtool/internal/geom"
	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// probe holds the keys that tell the two response shapes apart.
type probe struct {
	Document json.RawMessage `json:"document"`
	Nodes    json.RawMessage `json:"nodes"`
}

// Import converts a Figma REST API response.
func Import(data []byte) (*Result, error) {
	var p probe
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("figma: %w", err)
	}
	var c *converter
	switch {
	case len(p.Document) > 0:
		var f wire.File
		if err := json.Unmarshal(data, &f); err != nil {
			return nil, fmt.Errorf("figma file: %w", err)
		}
		c = newConverter(f.Name)
		c.addMeta(f.Components, f.Styles)
		c.importRoots([]*wire.Node{f.Document})
	case len(p.Nodes) > 0:
		var r wire.NodesResponse
		if err := json.Unmarshal(data, &r); err != nil {
			return nil, fmt.Errorf("figma nodes: %w", err)
		}
		c = newConverter(r.Name)
		c.importNodes(r)
	default:
		return nil, errors.New("figma: no document or nodes in the response")
	}
	if len(c.doc.Pages) == 0 {
		c.doc.Pages = []*model.Page{{ID: c.doc.NewID("page"), Name: "Page 1", Background: model.DefaultCanvas, Children: []*model.Node{}}}
	}
	c.relink()
	c.flushCounts()
	c.doc.Reindex()
	return &Result{Doc: c.doc, Warnings: c.warnings}, nil
}

// importNodes converts a nodes response: canvases become pages, other
// nodes go onto one page in ID order.
func (c *converter) importNodes(r wire.NodesResponse) {
	keys := make([]string, 0, len(r.Nodes))
	for k := range r.Nodes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var roots []*wire.Node
	for _, k := range keys {
		e := r.Nodes[k]
		if e == nil || e.Document == nil {
			c.warnf("node %s was not returned (deleted or no access)", k)
			continue
		}
		c.addMeta(e.Components, e.Styles)
		roots = append(roots, e.Document)
	}
	c.importRoots(roots)
}

// importRoots converts documents and canvases to pages, and gathers
// loose layers onto an extra page.
func (c *converter) importRoots(roots []*wire.Node) {
	var loose *model.Page
	for _, r := range roots {
		switch r.Type {
		case "DOCUMENT":
			for _, k := range r.Children {
				if k.Type != "CANVAS" {
					c.warnf("document child %q of type %s was skipped", k.Name, k.Type)
					continue
				}
				c.doc.Pages = append(c.doc.Pages, c.page(k))
			}
		case "CANVAS":
			c.doc.Pages = append(c.doc.Pages, c.page(r))
		default:
			if loose == nil {
				loose = &model.Page{ID: c.doc.NewID("page"), Name: "Imported nodes", Background: model.DefaultCanvas, Children: []*model.Node{}}
				c.doc.Pages = append(c.doc.Pages, loose)
			}
			if n := c.node(r, nil, geom.Identity); n != nil {
				loose.Children = append(loose.Children, n)
			}
		}
	}
}
