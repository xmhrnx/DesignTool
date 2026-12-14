package left

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/internal/model"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// PagesList shows the document's pages; click switches, double click
// renames, right click offers more.
type PagesList struct {
	s        *session.Session
	add      *widgets.IconButton
	collapse *widgets.IconButton
	open     bool
	renaming string
	rename   *widgets.TextField
	menuFor  string
	menu     *giode.MenuElement
}

// NewPagesList builds the list once.
func NewPagesList(s *session.Session) *PagesList {
	p := &PagesList{s: s, open: true}
	p.add = widgets.NewIconButton("plus", "Add page", func() { s.Editor.AddPage("") }).Size(24)
	p.collapse = widgets.NewIconButton("chevron-down", "Show or hide pages", func() { p.open = !p.open }).Size(24)
	p.rename = widgets.NewTextField("Page name", func() string {
		if pg := s.Editor.Doc.Page(p.renaming); pg != nil {
			return pg.Name
		}
		return ""
	}, func(v string) {
		id := p.renaming
		p.renaming = ""
		s.Editor.RenamePage(id, v)
	})
	p.menu = theme.Menu().
		Item("Rename", func() { p.startRename(p.menuFor) }).
		Item("Duplicate", func() { s.Editor.DuplicatePage(p.menuFor) }).
		Item("Move up", func() { p.move(-1) }).
		Item("Move down", func() { p.move(1) }).
		Separator().
		Item("Delete", func() { s.Error(s.Editor.DeletePage(p.menuFor)) })
	return p
}

func (p *PagesList) move(d int) {
	for i, pg := range p.s.Editor.Doc.Pages {
		if pg.ID == p.menuFor {
			p.s.Editor.MovePage(pg.ID, i+d)
			return
		}
	}
}

func (p *PagesList) startRename(id string) {
	if pg := p.s.Editor.Doc.Page(id); pg != nil {
		p.renaming = id
		p.rename.Input().SetText(pg.Name)
		p.rename.Input().Focus()
		p.rename.Input().SelectAll()
	}
}

// row is one page's entry.
func (p *PagesList) row(pg *model.Page) giode.Element {
	id := pg.ID
	press := giode.Keyed("page-row", id, func() *giode.PressableElement {
		return pageButton(func(st giode.PressState) giode.Element {
			page := p.s.Editor.Doc.Page(id)
			if page == nil {
				return emptyPage()
			}
			bg := "transparent"
			current := p.s.Editor.PageID == id
			switch {
			case current:
				bg = "theme.active"
			case st.Hovered:
				bg = "theme.hover"
			}
			var label giode.Element = p.rowText(page, current)
			if p.renaming == id {
				label = p.rename
			}
			return pageRow(bg, label)
		}).
			OnPrimaryClick(func(giode.ClickEvent) { p.s.Editor.SetPage(id) }).
			OnDoubleClick(func(giode.ClickEvent) { p.startRename(id) }).
			OnSecondaryClick(func(e giode.ClickEvent) { p.menuFor = id; p.menu.OpenAtClick(e) })
	})
	return press
}

// Layout draws the pages header and list.
func (p *PagesList) Layout(gtx giode.Context) giode.Dimensions {
	if p.renaming != "" && !p.rename.Input().Focused() {
		p.renaming = ""
	}
	if p.open {
		p.collapse.SetIcon("chevron-down")
	} else {
		p.collapse.SetIcon("chevron-right")
	}
	return p.panelView().Layout(gtx)
}

func (p *PagesList) rows() []giode.Element {
	rows := make([]giode.Element, 0, len(p.s.Editor.Doc.Pages))
	for _, pg := range p.s.Editor.Doc.Pages {
		rows = append(rows, p.row(pg))
	}
	return rows
}
