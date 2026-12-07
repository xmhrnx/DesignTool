package model

import (
	"encoding/json"
	"maps"
)

// Snapshot copies the document so another goroutine can read it (to
// save it, say) while this one keeps editing. Layers are deep-copied;
// strings and image bytes, which are never changed in place, are shared,
// so even a very large document copies quickly.
func (d *Document) Snapshot() *Document {
	c := *d
	c.index = nil
	c.Pages = make([]*Page, len(d.Pages))
	for i, p := range d.Pages {
		pc := *p
		pc.FlowStarts = append([]FlowStart(nil), p.FlowStarts...)
		pc.Guides = append([]Guide(nil), p.Guides...)
		pc.Children = make([]*Node, len(p.Children))
		for j, n := range p.Children {
			pc.Children[j] = n.Clone()
		}
		c.Pages[i] = &pc
	}
	c.Images = maps.Clone(d.Images)
	c.Comments = make([]*Thread, len(d.Comments))
	for i, t := range d.Comments {
		c.Comments[i] = t.Clone()
	}
	c.Versions = append([]*Version(nil), d.Versions...)
	// Variables and styles are few; a round trip copies them whole.
	copyJSON(&c.Collections, d.Collections)
	copyJSON(&c.Variables, d.Variables)
	copyJSON(&c.Styles, d.Styles)
	return &c
}

func copyJSON[T any](dst *T, src T) {
	if data, err := json.Marshal(src); err == nil {
		var v T
		if json.Unmarshal(data, &v) == nil {
			*dst = v
		}
	}
}
