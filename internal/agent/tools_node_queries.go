package agent

import (
	"designtool/internal/agent/nodeedit"
	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/spec"
)

type treeArgs struct {
	Page  string `json:"page,omitempty" description:"page ID or name; current page when empty"`
	Root  string `json:"root,omitempty" description:"layer ID to start from; the whole page when empty"`
	Depth int    `json:"depth,omitempty" description:"levels of children; 0 or less for all"`
}

type nodeArgs struct {
	ID string `json:"id"`
}

type findArgs struct {
	Query string `json:"query,omitempty" description:"case-insensitive substring of the name or text"`
	Type  string `json:"type,omitempty" description:"layer type filter"`
	Page  string `json:"page,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

func (t *tools) nodeQueries() {
	add(t, "get_tree", "Returns layers in compact spec form with IDs (the page's top level, or a subtree).",
		func(e *editor.Editor, in treeArgs) (any, error) {
			depth := in.Depth
			if depth <= 0 {
				depth = -1
			}
			if in.Root != "" {
				n := e.Node(in.Root)
				if n == nil {
					return nil, errNotFound("layer", in.Root)
				}
				return spec.Describe(n, depth), nil
			}
			p, err := pageOf(e, in.Page)
			if err != nil {
				return nil, err
			}
			out := make([]spec.Node, 0, len(p.Children))
			for _, n := range p.Children {
				out = append(out, spec.Describe(n, depth))
			}
			return map[string]any{"page": p.Name, "pageId": p.ID, "layers": out}, nil
		})
	add(t, "get_node", "Returns one layer as full node JSON (every field, without children), plus its page bounds and child IDs.",
		func(e *editor.Editor, in nodeArgs) (any, error) {
			n := e.Node(in.ID)
			if n == nil {
				return nil, errNotFound("layer", in.ID)
			}
			m, err := nodeedit.Fields(n.CloneShallow())
			if err != nil {
				return nil, err
			}
			kids := make([]string, len(n.Children))
			for i, c := range n.Children {
				kids[i] = c.ID
			}
			m["childIds"], m["pageBounds"] = kids, n.WorldBounds()
			if p := n.Parent(); p != nil {
				m["parentId"] = p.ID
			}
			return m, nil
		})
	add(t, "find_layers", "Finds layers by name/text substring and/or type on a page (or all pages with page:'*').",
		func(e *editor.Editor, in findArgs) (any, error) { return findLayers(e, in) })
}

func findLayers(e *editor.Editor, in findArgs) (any, error) {
	var pages []*model.Page
	if in.Page == "*" {
		pages = e.Doc.Pages
	} else {
		p, err := pageOf(e, in.Page)
		if err != nil {
			return nil, err
		}
		pages = []*model.Page{p}
	}
	var want model.NodeType
	if in.Type != "" {
		var err error
		if want, err = spec.NodeType(in.Type); err != nil {
			return nil, err
		}
	}
	limit := in.Limit
	if limit <= 0 {
		limit = 100
	}
	type hit struct {
		ID     string    `json:"id"`
		Name   string    `json:"name"`
		Type   string    `json:"type"`
		Page   string    `json:"page"`
		Bounds geom.Rect `json:"pageBounds"`
	}
	var out []hit
	for _, p := range pages {
		model.WalkAll(p.Children, func(n *model.Node) bool {
			if len(out) >= limit {
				return false
			}
			if (want == "" || n.Type == want) && matches(n, in.Query) {
				out = append(out, hit{n.ID, n.Name, string(n.Type), p.Name, n.WorldBounds()})
			}
			return true
		})
	}
	return out, nil
}
