package figma

import (
	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// styleTypes maps the keys of a node's styles map to style kinds.
var styleTypes = map[string]model.StyleType{
	"fill": model.StyleFill, "fills": model.StyleFill, "stroke": model.StyleFill, "strokes": model.StyleFill,
	"text": model.StyleText, "effect": model.StyleEffect, "grid": model.StyleGrid,
}

// applyStyles links n to the shared styles it uses. The API lists
// style names only, so each style takes its values from the first
// layer that uses it.
func (c *converter) applyStyles(n *model.Node, f *wire.Node) {
	for _, key := range sortedKeys(f.Styles) {
		t, ok := styleTypes[key]
		if !ok {
			continue
		}
		s := c.style(f.Styles[key], t, n, key)
		switch key {
		case "fill", "fills":
			n.FillStyleID = s.ID
		case "effect":
			n.EffectStyleID = s.ID
		case "text":
			if n.Text != nil {
				n.Text.StyleID = s.ID
			}
		}
	}
}

// style returns the imported style for a Figma style ID, creating it
// from n's values on first use.
func (c *converter) style(id string, t model.StyleType, n *model.Node, key string) *model.Style {
	if s, ok := c.styles[id]; ok {
		return s
	}
	meta := c.styleMeta[id]
	s := &model.Style{ID: c.doc.NewID("style"), Name: meta.Name, Type: t, Description: meta.Description}
	if s.Name == "" {
		s.Name = "Style " + id
	}
	switch key {
	case "fill", "fills":
		s.Paints = append(s.Paints, n.Fills...)
	case "stroke", "strokes":
		s.Paints = append(s.Paints, n.Strokes...)
	case "effect":
		s.Effects = append(s.Effects, n.Effects...)
	case "text":
		if n.Text != nil {
			ts := n.Text.Style
			s.Text = &ts
		}
	case "grid":
		s.Grids = append(s.Grids, n.LayoutGrids...)
	}
	c.styles[id] = s
	c.doc.Styles = append(c.doc.Styles, s)
	return s
}
