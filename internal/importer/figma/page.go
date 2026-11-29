package figma

import (
	"designtool/internal/geom"
	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// page converts a CANVAS.
func (c *converter) page(f *wire.Node) *model.Page {
	p := &model.Page{ID: c.doc.NewID("page"), Name: f.Name, Background: model.DefaultCanvas, Children: []*model.Node{}}
	if f.BackgroundColor != nil {
		p.Background = *f.BackgroundColor
	}
	for _, k := range f.Children {
		if n := c.node(k, nil, geom.Identity); n != nil {
			p.Children = append(p.Children, n)
		}
	}
	for _, fs := range f.FlowStartingPoints {
		p.FlowStarts = append(p.FlowStarts, model.FlowStart{NodeID: placeholder + fs.NodeID, Name: fs.Name})
	}
	return p
}
