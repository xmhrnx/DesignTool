package editor

import (
	"fmt"

	"designtool/internal/model"
)

// SetPage switches the page being edited.
func (e *Editor) SetPage(id string) {
	if e.Doc.Page(id) == nil || id == e.PageID {
		return
	}
	e.Commit()
	e.PageID = id
	e.selection, e.selected = nil, nil
	e.notify()
}

// AddPage appends a page and switches to it.
func (e *Editor) AddPage(name string) *model.Page {
	e.Begin("Add page")
	defer e.Commit()
	e.touchMeta()
	if name == "" {
		name = fmt.Sprintf("Page %d", len(e.Doc.Pages)+1)
	}
	p := &model.Page{ID: e.Doc.NewID("page"), Name: name, Background: model.DefaultCanvas, Children: []*model.Node{}}
	e.Doc.Pages = append(e.Doc.Pages, p)
	e.PageID = p.ID
	e.selection, e.selected = nil, nil
	return p
}

// RenamePage renames a page.
func (e *Editor) RenamePage(id, name string) {
	if p := e.Doc.Page(id); p != nil && name != "" {
		e.Do("Rename page", func() {
			e.touchPage(p)
			p.Name = name
		})
	}
}

// SetPageBackground sets a page's canvas color.
func (e *Editor) SetPageBackground(id string, c model.Color) {
	if p := e.Doc.Page(id); p != nil {
		e.Do("Page color", func() {
			e.touchPage(p)
			p.Background = c
		})
	}
}

// DeletePage removes a page; the last page can't be deleted.
func (e *Editor) DeletePage(id string) error {
	if len(e.Doc.Pages) <= 1 {
		return fmt.Errorf("a document needs at least one page")
	}
	e.Begin("Delete page")
	defer e.Commit()
	e.touchMeta()
	for i, p := range e.Doc.Pages {
		if p.ID == id {
			e.touchKids(p)
			for _, n := range append([]*model.Node(nil), p.Children...) {
				e.detach(n)
			}
			e.Doc.Pages = append(e.Doc.Pages[:i:i], e.Doc.Pages[i+1:]...)
			break
		}
	}
	if e.PageID == id {
		e.PageID = e.Doc.Pages[0].ID
		e.selection, e.selected = nil, nil
	}
	return nil
}

// DuplicatePage copies a page with fresh layer IDs.
func (e *Editor) DuplicatePage(id string) *model.Page {
	src := e.Doc.Page(id)
	if src == nil {
		return nil
	}
	e.Begin("Duplicate page")
	defer e.Commit()
	p := e.AddPage(src.Name + " copy")
	e.touchPage(p)
	p.Background = src.Background
	for _, n := range src.Children {
		c := n.Clone()
		e.freshIDs(c)
		if _, err := e.Insert(nil, -1, c); err != nil {
			continue
		}
	}
	return p
}

// MovePage moves a page to index.
func (e *Editor) MovePage(id string, index int) {
	e.Do("Move page", func() {
		e.touchMeta()
		pages := e.Doc.Pages
		for i, p := range pages {
			if p.ID == id {
				pages = append(pages[:i:i], pages[i+1:]...)
				index = max(0, min(index, len(pages)))
				e.Doc.Pages = append(pages[:index:index], append([]*model.Page{p}, pages[index:]...)...)
				return
			}
		}
	})
}
