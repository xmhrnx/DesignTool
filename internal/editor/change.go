package editor

import (
	"encoding/json"
	"slices"

	"designtool/internal/model"
)

// Change is everything one commit (or undo, or redo) changed, in a form
// that can be sent to another copy of the document and applied there.
// Layers travel whole (last writer wins per layer); comment threads
// merge their messages.
type Change struct {
	ID      string       `json:"id,omitempty"`     // set by the sender, echoed back
	Author  model.Author `json:"author"`           // who made it
	Label   string       `json:"label,omitempty"`  // "Move", "Edit Button"...
	Origin  string       `json:"origin,omitempty"` // participant that sent it
	Seq     uint64       `json:"seq,omitempty"`    // order on the server
	Nodes   []NodeRecord `json:"nodes,omitempty"`
	Deleted []string     `json:"deleted,omitempty"`
	Orders  []Order      `json:"orders,omitempty"`
	Pages   []PageRecord `json:"pages,omitempty"`
	// PageOrder lists every page ID when pages were added, removed or
	// reordered.
	PageOrder    []string                    `json:"pageOrder,omitempty"`
	Collections  []*model.VariableCollection `json:"collections,omitempty"`
	Variables    []*model.Variable           `json:"variables,omitempty"`
	Styles       []*model.Style              `json:"styles,omitempty"`
	Versions     []*model.Version            `json:"versions,omitempty"`
	Threads      []*model.Thread             `json:"threads,omitempty"`
	DeletedMeta  []string                    `json:"deletedMeta,omitempty"` // collection, variable, style and thread IDs
	Images       map[string][]byte           `json:"images,omitempty"`
	DocumentName string                      `json:"documentName,omitempty"`
}

// NodeRecord is one layer's fields (without children) and where it is.
type NodeRecord struct {
	Node   json.RawMessage `json:"node"`
	Parent string          `json:"parent,omitempty"`
	Page   string          `json:"page"`
}

// Order is the child order of a layer or (with Page set) a page.
type Order struct {
	Container string   `json:"container"`
	Page      bool     `json:"page,omitempty"`
	Children  []string `json:"children"`
}

// PageRecord is a page's fields.
type PageRecord struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Background model.Color       `json:"background"`
	FlowStarts []model.FlowStart `json:"flowStarts,omitempty"`
	Guides     []model.Guide     `json:"guides,omitempty"`
}

// Empty reports whether the change carries nothing.
func (c Change) Empty() bool {
	return len(c.Nodes) == 0 && len(c.Deleted) == 0 && len(c.Orders) == 0 && len(c.Pages) == 0 &&
		len(c.PageOrder) == 0 && len(c.Collections) == 0 && len(c.Variables) == 0 && len(c.Styles) == 0 && len(c.Versions) == 0 &&
		len(c.Threads) == 0 && len(c.DeletedMeta) == 0 && len(c.Images) == 0 && c.DocumentName == ""
}

// NodeIDs lists the layers the change touched.
func (c Change) NodeIDs() []string {
	var out []string
	for _, r := range c.Nodes {
		var head struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(r.Node, &head) == nil {
			out = append(out, head.ID)
		}
	}
	return out
}

type commitListener struct{ fn func(Change) }

// OnCommit registers fn to receive every change made here: commits,
// undos and redos, but not changes applied from elsewhere.
// Registration and cancellation are safe from other goroutines. The
// returned function stops future notifications. A commit already in
// progress can still call fn.
func (e *Editor) OnCommit(fn func(Change)) func() {
	listener := &commitListener{fn: fn}
	e.commitMu.Lock()
	e.commits = append(e.commits, listener)
	e.commitMu.Unlock()
	return func() {
		e.commitMu.Lock()
		defer e.commitMu.Unlock()
		if i := slices.Index(e.commits, listener); i >= 0 {
			e.commits = slices.Delete(e.commits, i, i+1)
		}
	}
}

// LastChange returns the last change made here.
func (e *Editor) LastChange() Change { return e.last }

// Changes counts the changes made here so far.
func (e *Editor) Changes() uint64 { return e.changes }

func (e *Editor) emit(c Change) {
	if c.Empty() {
		return
	}
	e.last = c
	e.changes++
	// A listener may unregister itself, so call it outside the lock.
	e.commitMu.Lock()
	listeners := slices.Clone(e.commits)
	e.commitMu.Unlock()
	for _, listener := range listeners {
		listener.fn(c)
	}
}
