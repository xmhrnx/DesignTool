package left

import (
	"github.com/xmhrnx/giode"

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
	p.menu = giode.Menu().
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
		return giode.Pressable(func(st giode.PressState) giode.Element {
			page := p.s.Editor.Doc.Page(id)
			if page == nil {
				return giode.Box(giode.Styles{})
			}
			bg := "transparent"
			current := p.s.Editor.PageID == id
			switch {
			case current:
				bg = "theme.active"
			case st.Hovered:
				bg = "theme.hover"
			}
			var label giode.Element = giode.Text(page.Name, theme.Ellipsis(giode.Styles{Color: "theme.text", FontSize: theme.FontBody,
				FontWeight: map[bool]giode.FontWeight{true: giode.FontWeightMedium, false: giode.FontWeightNormal}[current]}))
			if p.renaming == id {
				label = p.rename
			}
			return giode.Row(giode.Styles{Width: -1, Height: theme.RowHeight, Padding: giode.SymmetricInset(10, 0), Gap: 8,
				Align: giode.AlignCenter, Background: bg, BorderRadius: 5, Wrap: giode.WrapNoWrap},
				giode.Icon("page", giode.Styles{Width: 14, Height: 14, Color: "theme.muted"}),
				giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, label))
		}).Label("Page").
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
	kids := []giode.Element{giode.Row(giode.Styles{Width: -1, Height: 32, Align: giode.AlignCenter, Padding: giode.Inset{Left: 12, Right: 6}, Wrap: giode.WrapNoWrap},
		giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, giode.Text("Pages", theme.Strong)), p.add, p.collapse)}
	if p.open {
		var rows []giode.Element
		for _, pg := range p.s.Editor.Doc.Pages {
			rows = append(rows, p.row(pg))
		}
		kids = append(kids, giode.Stack(giode.Styles{Width: -1, Padding: giode.SymmetricInset(6, 0), Gap: 1}, rows...))
	}
	kids = append(kids, giode.Box(giode.Styles{Height: 6}), giode.Divider(giode.Styles{Color: "theme.divider"}))
	return giode.Stack(giode.Styles{Width: -1}, kids...).Layout(gtx)
}
