package model

import (
	"fmt"
	"strconv"
	"strings"
)

// SchemaVersion is the version of the file format this code writes.
const SchemaVersion = 1

// Document is a whole design file.
type Document struct {
	Schema      int                   `json:"schema"`
	Name        string                `json:"name"`
	Pages       []*Page               `json:"pages"`
	Collections []*VariableCollection `json:"variableCollections,omitempty"`
	Variables   []*Variable           `json:"variables,omitempty"`
	Styles      []*Style              `json:"styles,omitempty"`
	Images      map[string][]byte     `json:"images,omitempty"` // hash -> PNG/JPEG bytes
	Comments    []*Thread             `json:"comments,omitempty"`
	Versions    []*Version            `json:"versions,omitempty"`
	NextID      uint64                `json:"nextId"`

	index map[string]indexEntry
	rev   uint64
	idTag string
}

type indexEntry struct {
	node *Node
	page *Page
}

// NewDocument returns a document with one empty page.
func NewDocument(name string) *Document {
	d := &Document{Schema: SchemaVersion, Name: name, NextID: 1}
	d.Pages = []*Page{{ID: d.NewID("page"), Name: "Page 1", Background: DefaultCanvas}}
	d.Reindex()
	return d
}

// NewID returns a fresh ID such as "node:12" with the given prefix.
func (d *Document) NewID(prefix string) string {
	id := prefix + ":" + d.idTag + strconv.FormatUint(d.NextID, 10)
	d.NextID++
	return id
}

// SetIDTag makes new IDs unique to one collaborator ("node:k3.12"), so
// people editing the same document at once never mint the same ID.
func (d *Document) SetIDTag(tag string) {
	d.idTag = ""
	if tag != "" {
		d.idTag = tag + "."
	}
}

// Bump advances the document revision and returns it.
func (d *Document) Bump() uint64 {
	d.rev++
	return d.rev
}

// Rev is the document revision.
func (d *Document) Rev() uint64 { return d.rev }

// Reindex rebuilds the ID index and the parent links, and makes sure
// NextID is past every numeric ID in use.
func (d *Document) Reindex() {
	d.index = make(map[string]indexEntry)
	if d.NextID == 0 {
		d.NextID = 1
	}
	seen := func(id string) {
		if i := strings.LastIndexByte(id, ':'); i >= 0 {
			if v, err := strconv.ParseUint(id[i+1:], 10, 64); err == nil && v >= d.NextID {
				d.NextID = v + 1
			}
		}
	}
	for _, p := range d.Pages {
		seen(p.ID)
		LinkParents(p.Children)
		WalkAll(p.Children, func(n *Node) bool {
			d.index[n.ID] = indexEntry{n, p}
			seen(n.ID)
			return true
		})
	}
	for _, c := range d.Collections {
		seen(c.ID)
		for _, m := range c.Modes {
			seen(m.ID)
		}
	}
	for _, v := range d.Variables {
		seen(v.ID)
	}
	for _, s := range d.Styles {
		seen(s.ID)
	}
	for _, t := range d.Comments {
		seen(t.ID)
		for _, m := range t.Messages {
			seen(m.ID)
		}
	}
}

// Register adds n and its subtree to the index under page p.
func (d *Document) Register(n *Node, p *Page) {
	Walk(n, func(c *Node) bool {
		d.index[c.ID] = indexEntry{c, p}
		return true
	})
}

// Unregister removes n and its subtree from the index.
func (d *Document) Unregister(n *Node) {
	Walk(n, func(c *Node) bool {
		delete(d.index, c.ID)
		return true
	})
}

// Node finds a layer by ID.
func (d *Document) Node(id string) *Node { return d.index[id].node }

// PageOf returns the page a layer is on.
func (d *Document) PageOf(id string) *Page { return d.index[id].page }

// Page finds a page by ID.
func (d *Document) Page(id string) *Page {
	for _, p := range d.Pages {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// NodeCount is the number of layers in the document.
func (d *Document) NodeCount() int { return len(d.index) }

// Siblings returns the list holding n: its parent's children, or the
// top level of its page.
func (d *Document) Siblings(n *Node) []*Node {
	if n.parent != nil {
		return n.parent.Children
	}
	if p := d.PageOf(n.ID); p != nil {
		return p.Children
	}
	return nil
}

// Variable finds a variable by ID or by name.
func (d *Document) Variable(idOrName string) *Variable {
	for _, v := range d.Variables {
		if v.ID == idOrName || v.Name == idOrName {
			return v
		}
	}
	return nil
}

// Collection finds a variable collection by ID or name.
func (d *Document) Collection(idOrName string) *VariableCollection {
	for _, c := range d.Collections {
		if c.ID == idOrName || c.Name == idOrName {
			return c
		}
	}
	return nil
}

// Style finds a shared style by ID or name.
func (d *Document) Style(idOrName string) *Style {
	for _, s := range d.Styles {
		if s.ID == idOrName || s.Name == idOrName {
			return s
		}
	}
	return nil
}

// Components lists every main component in the document.
func (d *Document) Components() []*Node {
	var out []*Node
	for _, p := range d.Pages {
		WalkAll(p.Children, func(n *Node) bool {
			if n.Type == TypeComponent {
				out = append(out, n)
			}
			return n.Type != TypeInstance
		})
	}
	return out
}

// Instances lists the instances of component id.
func (d *Document) Instances(id string) []*Node {
	var out []*Node
	for _, e := range d.index {
		if e.node.Type == TypeInstance && e.node.ComponentID == id {
			out = append(out, e.node)
		}
	}
	return out
}

// ResolveVariable returns the value of variable id in the mode chosen
// for node n (its own or an ancestor's mode, else the default), following
// aliases.
func (d *Document) ResolveVariable(id string, n *Node) (Value, *Variable, error) {
	for depth := 0; depth < 16; depth++ {
		v := d.Variable(id)
		if v == nil {
			return Value{}, nil, fmt.Errorf("variable %q not found", id)
		}
		c := d.Collection(v.CollectionID)
		mode := ""
		for p := n; p != nil && mode == ""; p = p.parent {
			mode = p.VariableModes[v.CollectionID]
		}
		if mode == "" && c != nil {
			mode = c.DefaultMode
		}
		val, ok := v.Values[mode]
		if !ok && c != nil {
			val, ok = v.Values[c.DefaultMode]
		}
		if !ok {
			for _, any := range v.Values {
				val, ok = any, true
				break
			}
		}
		if !ok {
			return Value{}, v, fmt.Errorf("variable %q has no value", v.Name)
		}
		if val.Alias == "" {
			if val.kind == "" {
				val.kind = v.Type
			}
			return val, v, nil
		}
		id = val.Alias
	}
	return Value{}, nil, fmt.Errorf("variable %q: alias loop", id)
}
