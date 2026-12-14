package editor

import (
	"encoding/json"
	"fmt"
	"slices"

	"designtool/internal/model"
)

// Decode records once, before queuing or applying any part of the change.
type remoteChange struct {
	Change
	nodes []*model.Node
}

// ApplyRemote applies a change made in another copy of the document. It
// isn't recorded for undo and isn't reported to OnCommit. While a local
// gesture is open, the change waits until it's committed.
func (e *Editor) ApplyRemote(c Change) error {
	if c.Empty() {
		return nil
	}
	if slices.Contains(c.Collections, nil) || slices.Contains(c.Variables, nil) ||
		slices.Contains(c.Styles, nil) || slices.Contains(c.Versions, nil) || slices.Contains(c.Threads, nil) {
		return fmt.Errorf("remote change: null metadata record")
	}
	change := remoteChange{Change: c, nodes: make([]*model.Node, len(c.Nodes))}
	for i, record := range c.Nodes {
		var n model.Node
		if err := json.Unmarshal(record.Node, &n); err != nil {
			return fmt.Errorf("remote layer %d: %w", i, err)
		}
		if n.ID == "" {
			return fmt.Errorf("remote layer %d: missing ID", i)
		}
		change.nodes[i] = &n
	}
	e.applyRemote(change)
	return nil
}

func (e *Editor) applyRemote(c remoteChange) {
	if e.tx != nil {
		e.remote = append(e.remote, c)
		return
	}
	e.applyChange(c)
	e.Dirty = true
	e.pruneSelection()
	if e.Doc.Page(e.PageID) == nil {
		e.PageID = ""
		e.Page()
	}
	e.notify()
}

// applyQueued applies remote changes that waited for a commit.
func (e *Editor) applyQueued() {
	q := e.remote
	e.remote = nil
	for _, c := range q {
		e.applyRemote(c)
	}
}

func (e *Editor) applyChange(c remoteChange) {
	d := e.Doc
	rev := d.Bump()
	e.applyPages(c.Change)
	e.applyMeta(c.Change)
	created := map[string]*model.Node{}
	for _, n := range c.nodes {
		if live := d.Node(n.ID); live != nil {
			kids, parent := live.Children, live.Parent()
			*live = *n
			live.Children = kids
			live.SetParent(parent)
			created[n.ID] = live
			continue
		}
		n.Children = nil
		created[n.ID] = n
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
	for i, r := range c.Nodes {
		n := c.nodes[i]
		if mentioned[n.ID] || deleted[n.ID] || d.Node(n.ID) != nil {
			continue
		}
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
}
