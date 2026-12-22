package editor

import (
	"encoding/json"
	"reflect"

	"designtool/internal/model"
)

// changeTo describes moving the document from state other to state
// target, which is the document's current state.
func (e *Editor) changeTo(target, other state, label string) Change {
	c := Change{Author: e.Actor(), Label: label}
	for live, saved := range target.nodes {
		if saved == nil {
			// Instance sync replaces nodes while retaining their IDs.
			if other.nodes[live] != nil && e.Doc.Node(live.ID) == nil {
				c.Deleted = append(c.Deleted, live.ID)
			}
			continue
		}
		if e.Doc.Node(live.ID) != live {
			continue
		}
		if rec, ok := e.record(live, saved); ok {
			c.Nodes = append(c.Nodes, rec)
			if other.nodes[live] == nil {
				e.recordChildren(&c, live, target)
			}
		}
	}
	for cont := range target.children {
		switch v := cont.(type) {
		case *model.Node:
			if e.Doc.Node(v.ID) == v {
				c.Orders = append(c.Orders, Order{Container: v.ID, Children: ids(v.Children)})
			}
		case *model.Page:
			if e.Doc.Page(v.ID) == v {
				c.Orders = append(c.Orders, Order{Container: v.ID, Page: true, Children: ids(v.Children)})
			}
		}
	}
	for p := range target.pages {
		if e.Doc.Page(p.ID) == p {
			c.Pages = append(c.Pages, pageRecord(p))
		}
	}
	if target.meta != nil {
		e.metaChange(&c, other.meta, target.meta)
	}
	return c
}

// A new subtree needs explicit sibling orders even when inserted as a
// whole. Undoing a deletion can also restore descendants that weren't
// touched individually, so the peer needs their layer records too.
func (e *Editor) recordChildren(c *Change, parent *model.Node, target state) {
	if len(parent.Children) == 0 {
		return
	}
	if _, ordered := target.children[parent]; !ordered {
		c.Orders = append(c.Orders, Order{Container: parent.ID, Children: ids(parent.Children)})
	}
	for _, child := range parent.Children {
		if _, recorded := target.nodes[child]; recorded {
			continue
		}
		if rec, ok := e.record(child, child.CloneShallow()); ok {
			c.Nodes = append(c.Nodes, rec)
			e.recordChildren(c, child, target)
		}
	}
}

// record uses the transaction's childless snapshot for JSON and the live
// node for its location. This avoids cloning each layer a third time.
func (e *Editor) record(n, fields *model.Node) (NodeRecord, bool) {
	data, err := json.Marshal(fields)
	if err != nil {
		return NodeRecord{}, false
	}
	r := NodeRecord{Node: data}
	if p := n.Parent(); p != nil {
		r.Parent = p.ID
	}
	if pg := e.Doc.PageOf(n.ID); pg != nil {
		r.Page = pg.ID
	}
	return r, true
}

func ids(list []*model.Node) []string {
	out := make([]string, len(list))
	for i, n := range list {
		out[i] = n.ID
	}
	return out
}

func pageRecord(p *model.Page) PageRecord {
	return PageRecord{ID: p.ID, Name: p.Name, Background: p.Background, FlowStarts: p.FlowStarts, Guides: p.Guides}
}

// metaChange diffs the document-level lists.
func (e *Editor) metaChange(c *Change, before, after *docMeta) {
	if before == nil {
		before = &docMeta{}
	}
	if !samePages(before.pages, after.pages) {
		for _, p := range after.pages {
			c.PageOrder = append(c.PageOrder, p.ID)
			c.Pages = append(c.Pages, pageRecord(p))
		}
	}
	if before.name != after.name {
		c.DocumentName = after.name
	}
	c.Collections, c.DeletedMeta = diffByID(before.collections, after.collections, func(x *model.VariableCollection) string { return x.ID }, c.DeletedMeta)
	c.Variables, c.DeletedMeta = diffByID(before.variables, after.variables, func(x *model.Variable) string { return x.ID }, c.DeletedMeta)
	c.Styles, c.DeletedMeta = diffByID(before.styles, after.styles, func(x *model.Style) string { return x.ID }, c.DeletedMeta)
	c.Versions, c.DeletedMeta = diffByID(before.versions, after.versions, func(x *model.Version) string { return x.ID }, c.DeletedMeta)
	c.Threads, c.DeletedMeta = diffByID(before.comments, after.comments, func(x *model.Thread) string { return x.ID }, c.DeletedMeta)
	for k, v := range after.images {
		if _, ok := before.images[k]; !ok {
			if c.Images == nil {
				c.Images = map[string][]byte{}
			}
			c.Images[k] = v
		}
	}
}

func samePages(a, b []*model.Page) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// diffByID returns the items of after that are new or changed, and
// adds the IDs only before has to deleted.
func diffByID[T any](before, after []T, id func(T) string, deleted []string) ([]T, []string) {
	old := map[string]T{}
	for _, x := range before {
		old[id(x)] = x
	}
	var changed []T
	seen := map[string]bool{}
	for _, x := range after {
		k := id(x)
		seen[k] = true
		if prev, ok := old[k]; !ok || !reflect.DeepEqual(prev, x) {
			changed = append(changed, x)
		}
	}
	for _, x := range before {
		if !seen[id(x)] {
			deleted = append(deleted, id(x))
		}
	}
	return changed, deleted
}
