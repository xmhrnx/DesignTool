package editor

import (
	"encoding/json"
	"fmt"

	"designtool/internal/model"
)

// Copy keeps copies of the selected layers and returns them as JSON for
// the system clipboard.
func (e *Editor) Copy() ([]byte, error) {
	sel := e.TopLevelSelection()
	if len(sel) == 0 {
		return nil, fmt.Errorf("nothing selected")
	}
	// A smaller copy must release all previously copied subtrees.
	e.clipboard = make([]*model.Node, 0, len(sel))
	for _, n := range sel {
		c := n.Clone()
		// Keep the page position so pasting elsewhere lands in place.
		b := n.WorldBounds()
		if n.Rotation == 0 {
			c.X, c.Y = b.X, b.Y
		}
		e.clipboard = append(e.clipboard, c)
	}
	return json.Marshal(clipPayload{Kind: clipKind, Nodes: e.clipboard})
}

// Cut copies the selection and deletes it.
func (e *Editor) Cut() ([]byte, error) {
	data, err := e.Copy()
	if err != nil {
		return nil, err
	}
	e.Delete(e.Selection()...)
	return data, nil
}

// clipKind marks clipboard JSON written by this app.
const clipKind = "designtool/nodes"

type clipPayload struct {
	Kind  string        `json:"kind"`
	Nodes []*model.Node `json:"nodes"`
}

// Paste inserts the copied layers into the selected container (or the
// page) and selects them. Data from the system clipboard is used when
// given and valid; otherwise the internal clipboard.
func (e *Editor) Paste(data []byte) ([]string, error) {
	nodes := e.clipboard
	if len(data) > 0 {
		var p clipPayload
		if err := json.Unmarshal(data, &p); err == nil && p.Kind == clipKind {
			nodes = p.Nodes
		} else if parsed, err := ParseNodesJSON(data); err == nil {
			nodes = parsed
		}
	}
	if len(nodes) == 0 {
		return nil, fmt.Errorf("nothing to paste")
	}
	var parent *model.Node
	if sel := e.SelectedNodes(); len(sel) == 1 && sel[0].Type.IsFrameLike() && sel[0].Type != model.TypeInstance {
		parent = sel[0]
	}
	e.Begin("Paste")
	defer e.Commit()
	var ids []string
	for _, n := range nodes {
		c := n.Clone()
		e.freshIDs(c)
		if c.Type == model.TypeComponent && e.Doc.Node(n.ID) != nil {
			c.Type = model.TypeFrame
		}
		if parent != nil {
			local := PageToLocal(parent, c.Bounds().Min())
			c.X, c.Y = local.X, local.Y
		} else if e.Doc.Node(n.ID) != nil {
			c.X += 10
			c.Y += 10
		}
		if _, err := e.Insert(parent, -1, c); err != nil {
			return nil, err
		}
		ids = append(ids, c.ID)
	}
	e.Select(ids...)
	return ids, nil
}

// ParseNodesJSON reads one layer or an array of layers in node JSON.
func ParseNodesJSON(data []byte) ([]*model.Node, error) {
	var many []*model.Node
	if err := json.Unmarshal(data, &many); err == nil {
		return many, nil
	}
	var one model.Node
	if err := json.Unmarshal(data, &one); err != nil {
		return nil, err
	}
	if !one.Type.Valid() {
		return nil, fmt.Errorf("not a layer")
	}
	return []*model.Node{&one}, nil
}
