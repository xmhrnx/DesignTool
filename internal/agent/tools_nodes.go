package agent

import (
	"encoding/json"
	"fmt"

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

type buildArgs struct {
	Parent string    `json:"parent,omitempty" description:"container layer ID; the current page when empty"`
	Index  *int      `json:"index,omitempty" description:"position among the parent's children; on top when empty"`
	Spec   spec.Node `json:"spec" description:"the layer tree to create (see spec_reference)"`
	Select bool      `json:"select,omitempty"`
}

type updateArgs struct {
	ID   string    `json:"id"`
	Spec spec.Node `json:"spec" description:"fields to change, in spec form; type may be omitted; children are ignored"`
}

type patchArgs struct {
	ID    string         `json:"id"`
	Patch map[string]any `json:"patch" description:"raw node JSON fields to set (see get_node), e.g. {\"x\":10,\"fills\":[...]}; null removes a field"`
}

type idsArgs struct {
	IDs []string `json:"ids"`
}

type moveArgs struct {
	IDs    []string `json:"ids"`
	Parent string   `json:"parent,omitempty" description:"new container ID; page top level when empty"`
	Index  *int     `json:"index,omitempty"`
}

type boundsArgs struct {
	ID     string   `json:"id"`
	X      *float64 `json:"x,omitempty"`
	Y      *float64 `json:"y,omitempty"`
	Width  *float64 `json:"width,omitempty"`
	Height *float64 `json:"height,omitempty"`
}

type findArgs struct {
	Query string `json:"query,omitempty" description:"case-insensitive substring of the name or text"`
	Type  string `json:"type,omitempty" description:"layer type filter"`
	Page  string `json:"page,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

func (t *tools) nodeTools() {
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
			m, err := jsonOf(n.CloneShallow())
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
		func(e *editor.Editor, in updateArgs) (any, error) { return updateFromSpec(e, in) })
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

// updateFromSpec builds the spec as a throwaway layer and merges the
// fields the caller set onto a copy of the real one, then patches them.
func updateFromSpec(e *editor.Editor, in updateArgs) (any, error) {
	n := e.Node(in.ID)
	if n == nil {
		return nil, errNotFound("layer", in.ID)
	}
	raw, err := json.Marshal(in.Spec)
	if err != nil {
		return nil, err
	}
	var given map[string]any
	if err := json.Unmarshal(raw, &given); err != nil {
		return nil, err
	}
	delete(given, "type")
	delete(given, "children")
	delete(given, "id")
	s := in.Spec
	s.Type, s.Children = string(n.Type), nil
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
	next := n.CloneShallow()
	for key := range given {
		mergeKey(next, built, key)
	}
	full, err := jsonOf(next)
	if err != nil {
		return nil, err
	}
	patch := editor.Patch{}
	for key := range given {
		for _, field := range specFields[key] {
			patch[field] = full[field]
		}
	}
	if err := e.ApplyPatch(n.ID, patch); err != nil {
		return nil, err
	}
	return spec.Describe(n, 0), nil
}

// mergeKey copies what spec key sets from built into next.
func mergeKey(next, built *model.Node, key string) {
	switch key {
	case "layout", "gap", "padding", "align", "justify", "wrap", "columns", "rows", "rowGap":
		if built.Layout == nil {
			return
		}
		if next.Layout == nil {
			l := *built.Layout
			next.Layout = &l
			next.LayoutChild.SizingH, next.LayoutChild.SizingV = model.SizingHug, model.SizingHug
			return
		}
		l, b := next.Layout, built.Layout
		switch key {
		case "layout":
			l.Mode, l.Columns, l.Rows = b.Mode, b.Columns, b.Rows
		case "gap":
			l.Gap = b.Gap
			if b.PrimaryAlign == model.AlignSpaceBetween {
				l.PrimaryAlign = b.PrimaryAlign
			}
		case "padding":
			l.Padding = b.Padding
		case "align":
			l.CounterAlign = b.CounterAlign
		case "justify":
			l.PrimaryAlign = b.PrimaryAlign
		case "wrap":
			l.Wrap = b.Wrap
		case "columns", "rows":
			l.Columns, l.Rows = b.Columns, b.Rows
		case "rowGap":
			l.CounterGap = b.CounterGap
		}
	case "text", "fontSize", "fontWeight", "font", "italic", "lineHeight", "letterSpacing", "textAlign":
		if next.Text == nil || built.Text == nil {
			return
		}
		t, b := next.Text, built.Text
		switch key {
		case "text":
			t.Characters = b.Characters
		case "fontSize":
			t.Style.FontSize = b.Style.FontSize
		case "fontWeight":
			t.Style.FontWeight = b.Style.FontWeight
		case "font":
			t.Style.FontFamily = b.Style.FontFamily
		case "italic":
			t.Style.Italic = b.Style.Italic
		case "letterSpacing":
			t.Style.LetterSpacing = b.Style.LetterSpacing
		case "lineHeight":
			t.Style.LineHeight = b.Style.LineHeight
		case "textAlign":
			t.Style.Align = b.Style.Align
		}
	case "stroke":
		next.Strokes = built.Strokes
		if next.Stroke.Weight == 0 {
			next.Stroke = built.Stroke
		}
	case "strokeWidth":
		next.Stroke.Weight = built.Stroke.Weight
	case "strokeAlign":
		next.Stroke.Align = built.Stroke.Align
	case "width", "height", "absolute", "grow":
		next.W, next.H = pick(key == "width", built.W, next.W), pick(key == "height", built.H, next.H)
		lc := next.LayoutChild
		if key == "width" {
			lc.SizingH = built.LayoutChild.SizingH
			if next.Text != nil && next.Text.AutoResize == model.TextAutoWidth {
				next.Text.AutoResize = model.TextAutoHeight
			}
		}
		if key == "height" {
			lc.SizingV = built.LayoutChild.SizingV
		}
		if key == "absolute" {
			lc.Absolute = built.LayoutChild.Absolute
		}
		if key == "grow" && next.Parent() != nil && next.Parent().Layout != nil {
			if next.Parent().Layout.Mode == model.LayoutHorizontal {
				lc.SizingH = model.SizingFill
			} else {
				lc.SizingV = model.SizingFill
			}
		}
		next.LayoutChild = lc
	case "constrainH":
		next.Constraints.H = built.Constraints.H
	case "constrainV":
		next.Constraints.V = built.Constraints.V
	default:
		// Whole-field keys: copy every field the key maps to.
		bm, _ := jsonOf(built.CloneShallow())
		nm, _ := jsonOf(next)
		for _, f := range specFields[key] {
			if v, ok := bm[f]; ok {
				nm[f] = v
			} else {
				delete(nm, f)
			}
		}
		b, err := json.Marshal(nm)
		if err != nil {
			return
		}
		var cp model.Node
		if json.Unmarshal(b, &cp) == nil {
			parent := next.Parent()
			*next = cp
			next.SetParent(parent)
		}
	}
}

func pick(cond bool, a, b float64) float64 {
	if cond {
		return a
	}
	return b
}

// specFields maps spec keys to the node JSON fields they set.
var specFields = map[string][]string{
	"name": {"name"}, "x": {"x"}, "y": {"y"}, "width": {"width"}, "height": {"height"},
	"rotation": {"rotation"}, "opacity": {"opacity"}, "hidden": {"hidden"},
	"fill": {"fills"}, "stroke": {"strokes", "stroke"}, "strokeWidth": {"stroke"}, "strokeAlign": {"stroke"},
	"radius": {"cornerRadius", "cornerRadii"}, "shadow": {"effects"}, "blur": {"effects"}, "clip": {"clipContent"},
	"layout": {"layout"}, "gap": {"layout"}, "padding": {"layout"}, "align": {"layout"}, "justify": {"layout"}, "wrap": {"layout"}, "columns": {"layout"}, "rows": {"layout"}, "rowGap": {"layout"},
	"text": {"text"}, "fontSize": {"text"}, "fontWeight": {"text"}, "font": {"text"}, "italic": {"text"},
	"lineHeight": {"text"}, "letterSpacing": {"text"}, "textAlign": {"text"}, "color": {"fills"},
	"points": {"pointCount"}, "inner": {"innerRadius"}, "path": {"pathData"},
	"constrainH": {"constraints"}, "constrainV": {"constraints"}, "bind": {"bindings"},
	"absolute": {"layoutChild"}, "grow": {"layoutChild"},
	"component": {"componentId"}, "props": {"propValues"},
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
