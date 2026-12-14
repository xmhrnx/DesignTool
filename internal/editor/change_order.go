package editor

import (
	"designtool/internal/model"
)

// removeFromContainer takes n out of its parent or page list.
func (e *Editor) removeFromContainer(n *model.Node) {
	if p := n.Parent(); p != nil {
		p.Children = without(p.Children, n)
		return
	}
	if pg := e.Doc.PageOf(n.ID); pg != nil {
		pg.Children = without(pg.Children, n)
	}
}

func without(list []*model.Node, n *model.Node) []*model.Node {
	out := list[:0:0]
	for _, x := range list {
		if x != n {
			out = append(out, x)
		}
	}
	return out
}

// applyOrder sets a container's children: the order given, then any
// current children the change didn't mention (added concurrently by
// someone else), so nobody's new layers get lost.
func (e *Editor) applyOrder(o Order, lookup func(string) *model.Node, deleted, mentioned map[string]bool) {
	var cur []*model.Node
	var container any
	var parent *model.Node
	if o.Page {
		p := e.Doc.Page(o.Container)
		if p == nil {
			return
		}
		cur, container = p.Children, p
	} else {
		parent = lookup(o.Container)
		if parent == nil {
			return
		}
		cur, container = parent.Children, parent
	}
	next := make([]*model.Node, 0, len(o.Children))
	for _, id := range o.Children {
		n := lookup(id)
		if n == nil || deleted[id] {
			continue
		}
		if old := n.Parent(); old != nil && old != parent {
			old.Children = without(old.Children, n)
		} else if old == nil && e.Doc.Node(id) == n {
			if pg := e.Doc.PageOf(id); pg != nil && !(o.Page && pg.ID == o.Container) {
				pg.Children = without(pg.Children, n)
			}
		}
		n.SetParent(parent)
		next = append(next, n)
	}
	for _, n := range cur {
		if !mentioned[n.ID] && !deleted[n.ID] {
			next = append(next, n)
		}
	}
	setChildren(container, next)
}

// applyPages adds, updates, orders and removes pages.
func (e *Editor) applyPages(c Change) {
	d := e.Doc
	for _, r := range c.Pages {
		p := d.Page(r.ID)
		if p == nil {
			p = &model.Page{ID: r.ID, Children: []*model.Node{}}
			d.Pages = append(d.Pages, p)
		}
		p.Name, p.Background, p.FlowStarts, p.Guides = r.Name, r.Background, r.FlowStarts, r.Guides
	}
	if len(c.PageOrder) == 0 {
		return
	}
	var pages []*model.Page
	keep := map[string]bool{}
	for _, id := range c.PageOrder {
		if p := d.Page(id); p != nil {
			pages = append(pages, p)
			keep[id] = true
		}
	}
	for _, p := range d.Pages {
		if !keep[p.ID] {
			for _, n := range p.Children {
				d.Unregister(n)
			}
		}
	}
	if len(pages) > 0 {
		d.Pages = pages
	}
}
