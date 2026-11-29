package editor

import "designtool/internal/model"

// state is what a transaction remembers about the document before (or
// after) it: copies of every node it touched, the child lists of every
// container it restructured, page fields and, when touched, the
// document-level lists.
type state struct {
	nodes    map[*model.Node]*model.Node // live node -> field copy, nil when it didn't exist
	children map[any][]*model.Node       // *model.Node or *model.Page -> children
	pages    map[*model.Page]model.Page  // page fields
	meta     *docMeta                    // pages order, variables, styles
}

// docMeta is a copy of the document's top-level lists.
type docMeta struct {
	pages       []*model.Page
	collections []*model.VariableCollection
	variables   []*model.Variable
	styles      []*model.Style
	images      map[string][]byte
	comments    []*model.Thread
	versions    []*model.Version
	name        string
}

func newState() state {
	return state{
		nodes:    map[*model.Node]*model.Node{},
		children: map[any][]*model.Node{},
		pages:    map[*model.Page]model.Page{},
	}
}

func captureMeta(d *model.Document) *docMeta {
	m := &docMeta{pages: append([]*model.Page(nil), d.Pages...), images: map[string][]byte{}, name: d.Name,
		versions: append([]*model.Version(nil), d.Versions...)}
	for _, t := range d.Comments {
		m.comments = append(m.comments, t.Clone())
	}
	for k, v := range d.Images {
		m.images[k] = v
	}
	for _, c := range d.Collections {
		cc := *c
		cc.Modes = append([]model.VariableMode(nil), c.Modes...)
		m.collections = append(m.collections, &cc)
	}
	for _, v := range d.Variables {
		vv := *v
		vv.Values = map[string]model.Value{}
		for k, val := range v.Values {
			vv.Values[k] = val
		}
		m.variables = append(m.variables, &vv)
	}
	for _, s := range d.Styles {
		ss := *s
		ss.Paints = append([]model.Paint(nil), s.Paints...)
		ss.Effects = append([]model.Effect(nil), s.Effects...)
		if s.Text != nil {
			t := *s.Text
			ss.Text = &t
		}
		m.styles = append(m.styles, &ss)
	}
	return m
}

func children(c any) []*model.Node {
	switch v := c.(type) {
	case *model.Node:
		return v.Children
	case *model.Page:
		return v.Children
	}
	return nil
}

func setChildren(c any, kids []*model.Node) {
	kids = append([]*model.Node(nil), kids...)
	switch v := c.(type) {
	case *model.Node:
		v.Children = kids
	case *model.Page:
		v.Children = kids
	}
}

// apply writes s back into the document.
func (s state) apply(d *model.Document) {
	if s.meta != nil {
		d.Pages = append([]*model.Page(nil), s.meta.pages...)
		d.Images = map[string][]byte{}
		for k, v := range s.meta.images {
			d.Images[k] = v
		}
		restored := captureMeta(&model.Document{Collections: s.meta.collections, Variables: s.meta.variables, Styles: s.meta.styles, Comments: s.meta.comments})
		d.Collections, d.Variables, d.Styles, d.Comments = restored.collections, restored.variables, restored.styles, restored.comments
		d.Name = s.meta.name
		d.Versions = append([]*model.Version(nil), s.meta.versions...)
	}
	for p, fields := range s.pages {
		kids := p.Children
		*p = fields
		p.Children = kids
	}
	for live, saved := range s.nodes {
		if saved == nil {
			continue
		}
		kids := live.Children
		parent := live.Parent()
		*live = *saved.Clone()
		live.Children = kids
		live.SetParent(parent)
	}
	for c, kids := range s.children {
		setChildren(c, kids)
	}
}
