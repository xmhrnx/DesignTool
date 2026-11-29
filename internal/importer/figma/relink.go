package figma

import (
	"strings"

	"designtool/internal/model"
)

// relink replaces the Figma IDs parked in reference fields (with the
// placeholder prefix) by document IDs. References to nodes outside the
// imported data are cleared and counted.
func (c *converter) relink() {
	for _, p := range c.doc.Pages {
		model.WalkAll(p.Children, func(n *model.Node) bool {
			c.relinkNode(n)
			return true
		})
		starts := p.FlowStarts[:0]
		for _, fs := range p.FlowStarts {
			if id, ok := c.resolve(fs.NodeID); ok {
				fs.NodeID = id
				starts = append(starts, fs)
			}
		}
		p.FlowStarts = starts
	}
}

// relinkNode maps the references of one layer.
func (c *converter) relinkNode(n *model.Node) {
	if n.ComponentID != "" {
		id, ok := c.resolve(n.ComponentID)
		if !ok {
			c.count("%d instances use components that are not in this file; they were kept unlinked")
		}
		n.ComponentID = id
	}
	if n.SourceID != "" {
		id, _ := c.resolve(n.SourceID)
		n.SourceID = id
	}
	kept := n.Interactions[:0]
	for _, in := range n.Interactions {
		if in.DestinationID != "" {
			id, ok := c.resolve(in.DestinationID)
			if !ok {
				c.count("%d interactions lead to layers outside the imported data and were dropped")
				continue
			}
			in.DestinationID = id
		}
		kept = append(kept, in)
	}
	n.Interactions = kept
	for k, v := range n.PropValues {
		if strings.HasPrefix(v, placeholder) {
			n.PropValues[k], _ = c.resolve(v)
		}
	}
	for i, d := range n.ComponentDefs {
		if strings.HasPrefix(d.Default, placeholder) {
			n.ComponentDefs[i].Default, _ = c.resolve(d.Default)
		}
	}
}

// resolve maps a placeholder reference to a document ID; ok is false
// (and the ID empty) when the Figma node was not imported.
func (c *converter) resolve(ref string) (string, bool) {
	id, ok := c.ids[strings.TrimPrefix(ref, placeholder)]
	return id, ok
}
