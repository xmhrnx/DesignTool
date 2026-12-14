package nodeedit

import (
	"fmt"

	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/internal/spec"
)

// Update builds the spec as a throwaway layer and merges the
// fields the caller set onto a copy of the real one, then patches them.
func Update(e *editor.Editor, in Args) (any, error) {
	n := e.Node(in.ID)
	if n == nil {
		return nil, fmt.Errorf("layer %q not found", in.ID)
	}
	given := in.given
	if len(given) == 0 {
		return nil, fmt.Errorf("spec needs at least one field to update")
	}
	for key, raw := range given {
		if string(raw) == "null" {
			return nil, fmt.Errorf("null spec field %q: use patch_node to remove a field", key)
		}
		if _, ok := specFields[key]; !ok {
			return nil, fmt.Errorf("unknown spec field %q", key)
		}
	}
	s := in.Spec
	s.Type, s.Children = string(n.Type), nil
	if s.Component == "" && n.Type == model.TypeInstance {
		s.Component = n.ComponentID
	}
	if s.Layout == "" && n.HasAutoLayout() {
		s.Layout = "row"
		switch n.Layout.Mode {
		case model.LayoutVertical:
			s.Layout = "column"
		case model.LayoutGridMode:
			s.Layout = "grid"
			if s.Columns == 0 {
				s.Columns = n.Layout.Columns
			}
			if _, ok := given["rows"]; !ok {
				s.Rows = n.Layout.Rows
			}
		}
	}
	built, err := spec.Build(s, spec.DocResolver{Doc: e.Doc})
	if err != nil {
		return nil, err
	}
	if _, ok := given["opacity"]; ok {
		built.SetOpacity(s.Opacity)
	}
	if _, ok := given["text"]; ok && built.Text != nil {
		built.Text.Characters = s.Text
	}
	// Use built directly for whole fields. Merge individual properties
	// of compound fields on a copy, then encode each node just once.
	whole, err := Fields(built)
	if err != nil {
		return nil, fmt.Errorf("encode updated fields: %w", err)
	}
	next := n.CloneShallow()
	partial := make(map[string]bool)
	for key := range given {
		partial[key] = mergeKey(next, built, key)
	}
	if _, ok := given["grow"]; ok && n.Parent() != nil && n.Parent().Layout != nil {
		axis, size := &next.LayoutChild.SizingV, s.Height
		if n.Parent().Layout.Mode == model.LayoutHorizontal {
			axis, size = &next.LayoutChild.SizingH, s.Width
		}
		if s.Grow {
			*axis = model.SizingFill
		} else if size == nil && *axis == model.SizingFill {
			*axis = model.SizingFixed
		}
	}
	merged, err := Fields(next)
	if err != nil {
		return nil, fmt.Errorf("encode merged fields: %w", err)
	}
	patch := editor.Patch{}
	for key := range given {
		src := whole
		if partial[key] {
			src = merged
		}
		for _, field := range specFields[key] {
			patch[field] = src[field]
		}
	}
	if _, ok := given["width"]; ok && n.Text != nil && next.Text.AutoResize != n.Text.AutoResize {
		patch["text"] = merged["text"]
	}
	if err := e.ApplyPatch(n.ID, patch); err != nil {
		return nil, err
	}
	return spec.Describe(n, 0), nil
}
