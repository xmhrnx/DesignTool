package agent

import (
	"fmt"

	"designtool/internal/agent/nodeedit"
	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/internal/spec"
)

type buildArgs struct {
	Parent string    `json:"parent,omitempty" description:"container layer ID; the current page when empty"`
	Index  *int      `json:"index,omitempty" description:"position among the parent's children; on top when empty"`
	Spec   spec.Node `json:"spec" description:"the layer tree to create (see spec_reference)"`
	Select bool      `json:"select,omitempty"`
}

type patchArgs struct {
	ID    string         `json:"id"`
	Patch map[string]any `json:"patch" description:"raw node JSON fields to set (see get_node), e.g. {\"x\":10,\"fills\":[...]}; null removes a field"`
}

type idsArgs struct {
	IDs []string `json:"ids"`
}

type boundsArgs struct {
	ID     string   `json:"id"`
	X      *float64 `json:"x,omitempty"`
	Y      *float64 `json:"y,omitempty"`
	Width  *float64 `json:"width,omitempty"`
	Height *float64 `json:"height,omitempty"`
}

func (t *tools) nodeTools() {
	t.nodeQueries()
	add(t, "build", "Creates a whole layer tree from a spec in one step (see spec_reference). Returns the new root's ID and the created tree.",
		func(e *editor.Editor, in buildArgs) (any, error) {
			parent, err := container(e, in.Parent)
			if err != nil {
				return nil, err
			}
			idx := -1
			if in.Index != nil {
				idx = *in.Index
			}
			n, err := e.InsertSpec(parent, idx, in.Spec)
			if err != nil {
				return nil, err
			}
			if in.Select {
				e.Select(n.ID)
			}
			return map[string]any{"id": n.ID, "tree": spec.Describe(n, -1)}, nil
		})
	add(t, "update", "Changes layer fields given in spec form (only the fields you pass).",
		nodeedit.Update)
	add(t, "patch_node", "Sets raw node JSON fields on a layer: the precise, full-power edit (see get_node for the field names).",
		func(e *editor.Editor, in patchArgs) (any, error) {
			if err := e.ApplyPatch(in.ID, editor.Patch(in.Patch)); err != nil {
				return nil, err
			}
			return spec.Describe(e.Node(in.ID), 0), nil
		})
	add(t, "set_bounds", "Moves and/or resizes a layer (parent coordinates); resizing applies constraints to children.",
		func(e *editor.Editor, in boundsArgs) (any, error) {
			n := e.Node(in.ID)
			if n == nil {
				return nil, errNotFound("layer", in.ID)
			}
			r := n.Bounds()
			set := func(dst *float64, v *float64) {
				if v != nil {
					*dst = *v
				}
			}
			set(&r.X, in.X)
			set(&r.Y, in.Y)
			set(&r.W, in.Width)
			set(&r.H, in.Height)
			e.SetBounds(in.ID, r)
			return n.Bounds(), nil
		})
	add(t, "delete", "Deletes layers.", func(e *editor.Editor, in idsArgs) (any, error) {
		e.Delete(in.IDs...)
		return fmt.Sprintf("deleted %d", len(in.IDs)), nil
	})
}

// container resolves a parent ID ("" for the page top level).
func container(e *editor.Editor, id string) (*model.Node, error) {
	if id == "" {
		return nil, nil
	}
	n := e.Node(id)
	if n == nil {
		return nil, errNotFound("layer", id)
	}
	if !n.Type.IsContainer() {
		return nil, fmt.Errorf("%s %q can't hold layers", n.Type, n.Name)
	}
	return n, nil
}
