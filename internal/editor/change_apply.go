package editor

import (
	"encoding/json"
	"fmt"

	"designtool/internal/model"
)

// ApplyRemote applies a change made in another copy of the document. It
// isn't recorded for undo and isn't reported to OnCommit. While a local
// gesture is open, the change waits until it's committed.
func (e *Editor) ApplyRemote(c Change) error {
	if e.tx != nil {
		e.remote = append(e.remote, c)
		return nil
	}
	err := e.applyChange(c)
	e.Doc.Reindex()
	e.pruneSelection()
	if e.Doc.Page(e.PageID) == nil {
		e.PageID = ""
		e.Page()
	}
	e.notify()
	return err
}

// applyQueued applies remote changes that waited for a commit.
func (e *Editor) applyQueued() {
	q := e.remote
	e.remote = nil
	for _, c := range q {
		_ = e.ApplyRemote(c)
	}
}

func (e *Editor) applyChange(c Change) error {
	d := e.Doc
	rev := d.Bump()
	e.applyPages(c)
	e.applyMeta(c)
	created := map[string]*model.Node{}
	var firstErr error
	for _, r := range c.Nodes {
		var n model.Node
		if err := json.Unmarshal(r.Node, &n); err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("remote layer: %w", err)
			}
			continue
		}
		if live := d.Node(n.ID); live != nil {
			kids, parent := live.Children, live.Parent()
			*live = n
			live.Children = kids
			live.SetParent(parent)
			created[n.ID] = live
			continue
		}
		fresh := n
		fresh.Children = nil
		created[n.ID] = &fresh
	}
	deleted := map[string]bool{}
	for _, id := range c.Deleted {
		deleted[id] = true
		if n := d.Node(id); n != nil {
			e.removeFromContainer(n)
			d.Unregister(n)
		}
	}
	lookup := func(id string) *model.Node {
		if n := created[id]; n != nil {
			return n
		}
		return d.Node(id)
	}
	mentioned := map[string]bool{}
	for _, o := range c.Orders {
		for _, id := range o.Children {
			mentioned[id] = true
		}
	}
	for _, o := range c.Orders {
		e.applyOrder(o, lookup, deleted, mentioned)
	}
	// New layers no order placed: put them where their record says.
	for _, r := range c.Nodes {
		var head struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(r.Node, &head) != nil || mentioned[head.ID] || d.Node(head.ID) != nil {
			continue
		}
		n := created[head.ID]
		if parent := lookup(r.Parent); parent != nil {
			parent.Children = append(parent.Children, n)
		} else if p := d.Page(r.Page); p != nil {
			p.Children = append(p.Children, n)
		}
	}
	d.Reindex()
	for _, n := range created {
		if d.Node(n.ID) == n {
			n.Touch(rev)
		}
	}
	for _, p := range d.Pages {
		p.Touch(rev)
	}
	return firstErr
}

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
	var set func([]*model.Node)
	var parent *model.Node
	if o.Page {
		p := e.Doc.Page(o.Container)
		if p == nil {
			return
		}
		cur, set = p.Children, func(l []*model.Node) { p.Children = l }
	} else {
		parent = lookup(o.Container)
		if parent == nil {
			return
		}
		cur, set = parent.Children, func(l []*model.Node) { parent.Children = l }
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
	set(next)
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

// applyMeta updates variables, styles and comments.
func (e *Editor) applyMeta(c Change) {
	d := e.Doc
	gone := map[string]bool{}
	for _, id := range c.DeletedMeta {
		gone[id] = true
	}
	d.Collections = upsert(d.Collections, c.Collections, gone, func(x *model.VariableCollection) string { return x.ID },
		func(x *model.VariableCollection) *model.VariableCollection {
			y := *x
			y.Modes = append([]model.VariableMode(nil), x.Modes...)
			return &y
		})
	d.Variables = upsert(d.Variables, c.Variables, gone, func(x *model.Variable) string { return x.ID },
		func(x *model.Variable) *model.Variable {
			y := *x
			y.Values = map[string]model.Value{}
			for k, v := range x.Values {
				y.Values[k] = v
			}
			return &y
		})
	d.Styles = upsert(d.Styles, c.Styles, gone, func(x *model.Style) string { return x.ID },
		func(x *model.Style) *model.Style { y := *x; return &y })
	d.Versions = upsert(d.Versions, c.Versions, gone, func(x *model.Version) string { return x.ID },
		func(x *model.Version) *model.Version { y := *x; return &y })
	for _, t := range c.Threads {
		if cur := d.Thread(t.ID); cur != nil {
			mergeThread(cur, t)
		} else if !gone[t.ID] {
			d.Comments = append(d.Comments, t.Clone())
		}
	}
	if len(gone) > 0 {
		out := d.Comments[:0:0]
		for _, t := range d.Comments {
			if !gone[t.ID] {
				out = append(out, t)
			}
		}
		d.Comments = out
	}
	for k, v := range c.Images {
		if d.Images == nil {
			d.Images = map[string][]byte{}
		}
		d.Images[k] = v
	}
	if c.DocumentName != "" {
		d.Name = c.DocumentName
	}
}

// mergeThread takes the incoming thread's fields and the union of both
// threads' messages, so concurrent replies all survive.
func mergeThread(cur, in *model.Thread) {
	have := map[string]int{}
	for i, m := range cur.Messages {
		have[m.ID] = i
	}
	msgs := append([]model.Message(nil), cur.Messages...)
	for _, m := range in.Messages {
		if i, ok := have[m.ID]; ok {
			msgs[i] = m
		} else {
			msgs = append(msgs, m)
		}
	}
	c := in.Clone()
	c.Messages = msgs
	*cur = *c
}

// upsert replaces items by ID, appends new ones and drops deleted ones.
func upsert[T any](list, in []T, gone map[string]bool, id func(T) string, clone func(T) T) []T {
	idx := map[string]int{}
	out := make([]T, 0, len(list)+len(in))
	for _, x := range list {
		if !gone[id(x)] {
			idx[id(x)] = len(out)
			out = append(out, x)
		}
	}
	for _, x := range in {
		if i, ok := idx[id(x)]; ok {
			out[i] = clone(x)
		} else if !gone[id(x)] {
			idx[id(x)] = len(out)
			out = append(out, clone(x))
		}
	}
	return out
}
