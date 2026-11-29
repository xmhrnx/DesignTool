package agent

import (
	"fmt"

	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/internal/spec"
)

type styleArgs struct {
	Name   string     `json:"name" description:"slash-grouped name, e.g. Text/Heading 1"`
	Type   string     `json:"type" enum:"FILL,TEXT,EFFECT"`
	From   string     `json:"from,omitempty" description:"take the values from this layer"`
	Fill   any        `json:"fill,omitempty" description:"FILL styles: like spec fill"`
	Text   *spec.Node `json:"text,omitempty" description:"TEXT styles: fontSize, fontWeight, font, lineHeight, italic"`
	Shadow any        `json:"shadow,omitempty" description:"EFFECT styles: like spec shadow"`
}

type applyStyleArgs struct {
	Style string   `json:"style" description:"style ID or name"`
	IDs   []string `json:"ids"`
}

func (t *tools) styleTools() {
	add(t, "list_styles", "Lists shared fill, text and effect styles.", func(e *editor.Editor, _ struct{}) (any, error) {
		return e.Doc.Styles, nil
	})
	add(t, "create_style", "Creates a shared style from values or from a layer.", func(e *editor.Editor, in styleArgs) (any, error) {
		st, err := buildStyle(e, in)
		if err != nil {
			return nil, err
		}
		return e.CreateStyle(st), nil
	})
	add(t, "apply_style", "Applies a shared style to layers; they follow later edits to the style.",
		func(e *editor.Editor, in applyStyleArgs) (any, error) {
			return "applied", e.ApplyStyle(in.Style, in.IDs...)
		})
}

func buildStyle(e *editor.Editor, in styleArgs) (model.Style, error) {
	st := model.Style{Name: in.Name, Type: model.StyleType(in.Type)}
	if in.From != "" {
		n := e.Node(in.From)
		if n == nil {
			return st, errNotFound("layer", in.From)
		}
		switch st.Type {
		case model.StyleFill:
			st.Paints = n.Fills
		case model.StyleEffect:
			st.Effects = n.Effects
		case model.StyleText:
			if n.Text == nil {
				return st, fmt.Errorf("%q is not a text layer", n.Name)
			}
			ts := n.Text.Style
			st.Text = &ts
		}
		return st, nil
	}
	sn := spec.Node{Type: "rect", Fill: in.Fill, Shadow: in.Shadow}
	if in.Text != nil {
		sn = *in.Text
		sn.Type = "text"
	}
	built, err := spec.Build(sn, spec.DocResolver{Doc: e.Doc})
	if err != nil {
		return st, err
	}
	switch st.Type {
	case model.StyleFill:
		st.Paints = built.Fills
	case model.StyleEffect:
		st.Effects = built.Effects
	case model.StyleText:
		if built.Text == nil {
			return st, fmt.Errorf("text style needs text values")
		}
		ts := built.Text.Style
		st.Text = &ts
	default:
		return st, fmt.Errorf("unknown style type %q", in.Type)
	}
	return st, nil
}
