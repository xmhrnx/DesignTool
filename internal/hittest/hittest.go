// Package hittest finds the layers under a point or inside a marquee,
// following the selection rules of the canvas: top-level frames act as
// artboards whose children are picked directly, groups and instances
// are picked whole unless the pick is deep.
package hittest

import (
	"designtool/internal/geom"
	"designtool/internal/model"
)

// Options tune a pick.
type Options struct {
	// Deep picks the innermost layer, ignoring groups and instances.
	Deep bool
	// Scope is a container the user has entered (by double click); its
	// children are picked directly.
	Scope *model.Node
	// Tolerance widens thin shapes (lines, strokes) in page units.
	Tolerance float64
}

// At returns the layer to select at page point p, or nil.
func At(page *model.Page, p geom.Vec, o Options) *model.Node {
	path := deepest(page.Children, geom.Identity, p, o.Tolerance)
	if len(path) == 0 {
		return nil
	}
	if o.Deep {
		return path[len(path)-1]
	}
	return choose(path, o.Scope)
}

// Path returns every layer under p from the top-level one down to the
// innermost, for "select layer" menus.
func Path(page *model.Page, p geom.Vec, tol float64) []*model.Node {
	return deepest(page.Children, geom.Identity, p, tol)
}

// choose picks the selectable layer along a hit path.
func choose(path []*model.Node, scope *model.Node) *model.Node {
	start := 0
	if scope != nil {
		for i, n := range path {
			if n == scope && i+1 < len(path) {
				return pickFrom(path[i+1:])
			}
		}
	}
	// A top-level frame with something under the pointer behaves as an
	// artboard: pick inside it.
	if len(path) > 1 && isArtboard(path[0]) {
		start = 1
	}
	return pickFrom(path[start:])
}

// pickFrom selects the outermost layer of what's left of the path;
// double clicks (Scope) and Deep picks reach further in.
func pickFrom(path []*model.Node) *model.Node {
	if len(path) == 0 {
		return nil
	}
	return path[0]
}

func isArtboard(n *model.Node) bool {
	return n.Parent() == nil && !n.IsSticky() && (n.Type == model.TypeFrame || n.Type == model.TypeSection ||
		n.Type == model.TypeComponentSet) && len(n.Children) > 0
}

// deepest returns the path to the topmost layer at p.
func deepest(list []*model.Node, parent geom.Affine, p geom.Vec, tol float64) []*model.Node {
	for i := len(list) - 1; i >= 0; i-- {
		n := list[i]
		if n.Hidden || n.Locked {
			continue
		}
		m := parent.Mul(n.LocalTransform())
		local := m.Invert().Apply(p)
		inBox := local.X >= -tol && local.Y >= -tol && local.X <= n.W+tol && local.Y <= n.H+tol
		if len(n.Children) > 0 && (inBox || !n.ClipContent) {
			if sub := deepest(n.Children, m, p, tol); len(sub) > 0 {
				return append([]*model.Node{n}, sub...)
			}
		}
		if inBox && contains(n, local, tol) {
			return []*model.Node{n}
		}
	}
	return nil
}

// contains tests a point in the node's own coordinates against its shape.
func contains(n *model.Node, p geom.Vec, tol float64) bool {
	switch n.Type {
	case model.TypeEllipse:
		if n.W <= 0 || n.H <= 0 {
			return false
		}
		dx, dy := (p.X-n.W/2)/(n.W/2+tol), (p.Y-n.H/2)/(n.H/2+tol)
		return dx*dx+dy*dy <= 1
	case model.TypeGroup:
		return false // groups are hit through their children
	case model.TypeLine:
		return p.Y >= -max(tol, 4) && p.Y <= max(tol, 4)
	}
	return true
}

// InRect returns the layers of list whose page bounds intersect r.
func InRect(list []*model.Node, r geom.Rect) []*model.Node {
	var out []*model.Node
	for _, n := range list {
		if n.Hidden || n.Locked {
			continue
		}
		if n.WorldBounds().Intersects(r) {
			out = append(out, n)
		}
	}
	return out
}

// MarqueeScope returns the list a marquee starting at p selects from:
// the children of the artboard it starts in, or the page's top level.
func MarqueeScope(page *model.Page, p geom.Vec) []*model.Node {
	for i := len(page.Children) - 1; i >= 0; i-- {
		n := page.Children[i]
		if !n.Hidden && isArtboard(n) && n.WorldBounds().Contains(p) {
			return n.Children
		}
	}
	return page.Children
}
