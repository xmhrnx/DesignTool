package editor

import (
	"fmt"
	"sort"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Delete removes layers and everything inside them.
func (e *Editor) Delete(ids ...string) {
	e.Begin("Delete")
	defer e.Commit()
	for _, id := range ids {
		n := e.Doc.Node(id)
		if n == nil {
			continue
		}
		e.detach(n)
	}
	e.pruneSelection()
}

// detach takes n out of its container, recording the change.
func (e *Editor) detach(n *model.Node) {
	c := e.containerOf(n.Parent())
	if n.Parent() == nil {
		c = e.Doc.PageOf(n.ID)
	}
	e.touchKids(c)
	kids := children(c)
	if i := model.IndexOf(kids, n); i >= 0 {
		setChildren(c, append(kids[:i:i], kids[i+1:]...))
	}
	e.touch(n)
	e.Doc.Unregister(n)
	n.SetParent(nil)
}

// MoveTo puts layers into parent (nil for the page top level) at index,
// keeping where they are on the page.
func (e *Editor) MoveTo(ids []string, parent *model.Node, index int) error {
	if parent != nil && !parent.Type.IsContainer() {
		return fmt.Errorf("%q can't hold layers", parent.Name)
	}
	e.Begin("Move layers")
	defer e.Commit()
	page := e.Page()
	if parent != nil {
		page = e.Doc.PageOf(parent.ID)
	}
	for _, id := range ids {
		n := e.Doc.Node(id)
		if n == nil || n == parent || (parent != nil && model.IsAncestor(n, parent)) {
			continue
		}
		world := n.WorldTransform()
		oldParent := n.Parent()
		sameParent := oldParent == parent && e.Doc.PageOf(n.ID) == page
		oldIndex := model.IndexOf(e.Doc.Siblings(n), n)
		e.detach(n)
		c := any(page)
		if parent != nil {
			c = parent
		}
		e.touchKids(c)
		kids := children(c)
		at := index
		if at < 0 || at > len(kids) {
			at = len(kids)
		}
		if sameParent && oldIndex < at && index >= 0 {
			at--
		}
		setChildren(c, append(kids[:at:at], append([]*model.Node{n}, kids[at:]...)...))
		n.SetParent(parent)
		// Keep the layer where it was on the page.
		origin := world.Apply(geom.Vec{})
		local := PageToLocal(parent, origin)
		if n.Rotation == 0 {
			n.X, n.Y = local.X, local.Y
		}
		e.Doc.Register(n, page)
		e.touch(n)
		if index >= 0 {
			index = at + 1
		}
	}
	return nil
}

// ZOrder moves layers among their siblings.
type ZOrder int

// Z-order moves.
const (
	BringForward ZOrder = iota
	SendBackward
	BringToFront
	SendToBack
)

// Reorder changes the stacking order of the selected layers.
func (e *Editor) Reorder(z ZOrder) {
	e.Begin("Reorder")
	defer e.Commit()
	for _, n := range e.TopLevelSelection() {
		c := e.containerOf(n.Parent())
		e.touchKids(c)
		kids := children(c)
		i := model.IndexOf(kids, n)
		j := i
		switch z {
		case BringForward:
			j = min(len(kids)-1, i+1)
		case SendBackward:
			j = max(0, i-1)
		case BringToFront:
			j = len(kids) - 1
		case SendToBack:
			j = 0
		}
		if i == j || i < 0 {
			continue
		}
		kids = append(kids[:i:i], kids[i+1:]...)
		kids = append(kids[:j:j], append([]*model.Node{n}, kids[j:]...)...)
		setChildren(c, kids)
	}
}

// Group wraps the selected layers in a group (or a frame when asFrame)
// and selects it.
func (e *Editor) Group(asFrame bool) (*model.Node, error) {
	sel := e.TopLevelSelection()
	if len(sel) == 0 {
		return nil, fmt.Errorf("nothing selected")
	}
	parent := sel[0].Parent()
	for _, n := range sel {
		if n.Parent() != parent {
			return nil, fmt.Errorf("group layers that share a parent")
		}
	}
	e.Begin("Group")
	defer e.Commit()
	kind := model.TypeGroup
	if asFrame {
		kind = model.TypeFrame
	}
	g := NewNode(kind)
	if asFrame {
		g.Fills = nil
		g.ClipContent = false
	}
	var box geom.Rect
	for _, n := range sel {
		box = box.Union(n.LocalTransform().BoundsOf(geom.Rect{W: n.W, H: n.H}))
	}
	g.X, g.Y, g.W, g.H = box.X, box.Y, box.W, box.H
	kids := e.Doc.Siblings(sel[0])
	top := 0
	for _, n := range sel {
		top = max(top, model.IndexOf(kids, n))
	}
	if _, err := e.Insert(parent, top+1, g); err != nil {
		return nil, err
	}
	ids := make([]string, len(sel))
	sort.SliceStable(sel, func(i, j int) bool { return model.IndexOf(kids, sel[i]) < model.IndexOf(kids, sel[j]) })
	for i, n := range sel {
		ids[i] = n.ID
	}
	if err := e.MoveTo(ids, g, -1); err != nil {
		return nil, err
	}
	e.Select(g.ID)
	return g, nil
}

// Ungroup replaces selected groups and frames by their children.
func (e *Editor) Ungroup() {
	e.Begin("Ungroup")
	defer e.Commit()
	var out []string
	for _, g := range e.TopLevelSelection() {
		if !g.Type.IsContainer() || len(g.Children) == 0 || g.Type == model.TypeInstance {
			continue
		}
		parent := g.Parent()
		idx := model.IndexOf(e.Doc.Siblings(g), g)
		ids := make([]string, len(g.Children))
		for i, c := range g.Children {
			ids[i] = c.ID
		}
		if err := e.MoveTo(ids, parent, idx+1); err != nil {
			continue
		}
		e.Delete(g.ID)
		out = append(out, ids...)
	}
	if len(out) > 0 {
		e.Select(out...)
	}
}

// Duplicate copies the selected layers next to the originals, offset by
// (dx, dy), and selects the copies.
func (e *Editor) Duplicate(dx, dy float64) []string {
	e.Begin("Duplicate")
	defer e.Commit()
	var ids []string
	for _, n := range e.TopLevelSelection() {
		c := n.Clone()
		e.freshIDs(c)
		c.X += dx
		c.Y += dy
		if c.Type == model.TypeComponent {
			c.Type = model.TypeFrame // a copy of a main component is a plain frame
		}
		idx := model.IndexOf(e.Doc.Siblings(n), n)
		if _, err := e.Insert(n.Parent(), idx+1, c); err == nil {
			ids = append(ids, c.ID)
		}
	}
	e.Select(ids...)
	return ids
}
