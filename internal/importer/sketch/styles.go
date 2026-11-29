package sketch

import (
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// libraryPrefix starts the description of styles copied from libraries.
const libraryPrefix = "From library "

// sharedStyles imports document.json's layer and text styles, local
// and copied from libraries. A layer style becomes a fill style and/or
// an effect style (the model keeps them apart); borders are not kept.
func (c *converter) sharedStyles(d *wire.Document) {
	if d.LayerStyles != nil {
		for _, s := range d.LayerStyles.Objects {
			c.layerStyle(s, "")
		}
	}
	for _, f := range d.ForeignLayerStyles {
		c.layerStyle(f.LocalSharedStyle, f.SourceLibraryName)
	}
	if d.LayerTextStyles != nil {
		for _, s := range d.LayerTextStyles.Objects {
			c.textStyle(s, "")
		}
	}
	for _, f := range d.ForeignTextStyles {
		c.textStyle(f.LocalSharedStyle, f.SourceLibraryName)
	}
}

// newStyle adds a style to the document.
func (c *converter) newStyle(s wire.SharedStyle, t model.StyleType, library string) *model.Style {
	st := &model.Style{ID: c.doc.NewID("style"), Name: s.Name, Type: t}
	if library != "" {
		st.Description = libraryPrefix + library
	}
	c.doc.Styles = append(c.doc.Styles, st)
	return st
}

// layerStyle imports one shared layer style. Gradient angles are
// computed on a unit box.
func (c *converter) layerStyle(s wire.SharedStyle, library string) {
	fills := c.paints(s.Value.Fills, 1, 1)
	effects := c.effects(&s.Value)
	if len(fills) > 0 {
		st := c.newStyle(s, model.StyleFill, library)
		st.Paints = fills
		c.fillStyles[s.ObjectID] = st.ID
	}
	if len(effects) > 0 {
		st := c.newStyle(s, model.StyleEffect, library)
		st.Effects = effects
		c.effectStyles[s.ObjectID] = st.ID
	}
	if len(fills) == 0 && len(effects) == 0 {
		c.emptyStyles[s.ObjectID] = true
		c.count("%d layer styles had no fills or effects (only borders, which styles cannot hold) and were skipped")
	}
}

// textStyle imports one shared text style; its color becomes the
// style's paint.
func (c *converter) textStyle(s wire.SharedStyle, library string) {
	if s.Value.TextStyle == nil {
		c.emptyStyles[s.ObjectID] = true
		c.count("%d text styles had no typography and were skipped")
		return
	}
	a := &s.Value.TextStyle.EncodedAttributes
	ts := c.typography(a)
	st := c.newStyle(s, model.StyleText, library)
	st.Text = &ts
	if a.Color != nil {
		st.Paints = []model.Paint{model.Solid(toColor(a.Color))}
	}
	c.textStyles[s.ObjectID] = st.ID
}

// applySharedStyle links a layer to the imported styles of its shared
// style.
func (c *converter) applySharedStyle(n *model.Node, l *wire.Layer) {
	id := l.SharedStyleID
	if id == "" || c.emptyStyles[id] {
		return
	}
	if n.Text != nil {
		if sid, ok := c.textStyles[id]; ok {
			n.Text.StyleID = sid
			return
		}
	}
	fill, hasFill := c.fillStyles[id]
	effect, hasEffect := c.effectStyles[id]
	if hasFill {
		n.FillStyleID = fill
	}
	if hasEffect {
		n.EffectStyleID = effect
	}
	if !hasFill && !hasEffect {
		c.count("%d layers use shared styles that are not in this file; they keep their own appearance")
	}
}
