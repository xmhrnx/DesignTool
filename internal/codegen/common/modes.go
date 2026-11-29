package common

import (
	"sort"

	"designtool/internal/model"
)

// modeNames lists the names of the variable modes n chooses, sorted.
func (r *Resolver) modeNames(n *model.Node) []string {
	var out []string
	for collID, modeID := range n.VariableModes {
		if name := ModeName(r.doc, collID, modeID); name != "" {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// ModeName returns the name of mode modeID of collection collID, "" when
// either is unknown.
func ModeName(doc *model.Document, collID, modeID string) string {
	c := doc.Collection(collID)
	if c == nil {
		return ""
	}
	for _, m := range c.Modes {
		if m.ID == modeID {
			return m.Name
		}
	}
	return ""
}
