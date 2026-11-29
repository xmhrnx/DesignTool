package editor

import (
	"fmt"

	"designtool/internal/model"
)

// CreateStyle adds a shared style; its ID is assigned here.
func (e *Editor) CreateStyle(s model.Style) *model.Style {
	e.Begin("Create style")
	defer e.Commit()
	e.touchMeta()
	s.ID = e.Doc.NewID("style")
	e.Doc.Styles = append(e.Doc.Styles, &s)
	return &s
}

// UpdateStyle replaces a style's content and re-applies it to every
// layer that uses it.
func (e *Editor) UpdateStyle(id string, fn func(s *model.Style)) error {
	if e.Doc.Style(id) == nil {
		return fmt.Errorf("style %q not found", id)
	}
	e.Begin("Edit style")
	defer e.Commit()
	e.touchMeta()
	s := e.Doc.Style(id)
	fn(s)
	for _, p := range e.Doc.Pages {
		model.WalkAll(p.Children, func(n *model.Node) bool {
			if n.FillStyleID == s.ID || n.EffectStyleID == s.ID || (n.Text != nil && n.Text.StyleID == s.ID) {
				e.touch(n)
				applyStyle(n, s)
			}
			return true
		})
	}
	return nil
}

// DeleteStyle removes a style; layers keep its current values.
func (e *Editor) DeleteStyle(id string) {
	e.Do("Delete style", func() {
		e.touchMeta()
		for i, s := range e.Doc.Styles {
			if s.ID == id {
				e.Doc.Styles = append(e.Doc.Styles[:i:i], e.Doc.Styles[i+1:]...)
				return
			}
		}
	})
}

// ApplyStyle applies a shared style to layers.
func (e *Editor) ApplyStyle(styleID string, ids ...string) error {
	s := e.Doc.Style(styleID)
	if s == nil {
		return fmt.Errorf("style %q not found", styleID)
	}
	e.Begin("Apply style")
	defer e.Commit()
	for _, id := range ids {
		if n := e.Doc.Node(id); n != nil {
			e.touch(n)
			applyStyle(n, s)
			switch s.Type {
			case model.StyleFill:
				n.MarkOverride("fills")
			case model.StyleText:
				n.MarkOverride("text")
			case model.StyleEffect:
				n.MarkOverride("effects")
			}
		}
	}
	return nil
}

func applyStyle(n *model.Node, s *model.Style) {
	switch s.Type {
	case model.StyleFill:
		n.Fills = append([]model.Paint(nil), s.Paints...)
		n.FillStyleID = s.ID
	case model.StyleText:
		if n.Text != nil && s.Text != nil {
			n.Text.Style = *s.Text
			n.Text.StyleID = s.ID
		}
	case model.StyleEffect:
		n.Effects = append([]model.Effect(nil), s.Effects...)
		n.EffectStyleID = s.ID
	case model.StyleGrid:
		n.LayoutGrids = append([]model.LayoutGrid(nil), s.Grids...)
	}
}
