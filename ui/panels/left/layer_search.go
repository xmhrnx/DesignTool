package left

import (
	"strconv"

	"gioui.org/io/key"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/virtuallist"

	"designtool/internal/model"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

type layerSearch struct {
	s           *session.Session
	open        bool
	field       *input.Input
	filter      *dropdown.Select
	closeButton *widgets.IconButton
	list        *giode.VirtualListElement
	matches     layerMatches
}

func newLayerSearch(s *session.Session) *layerSearch {
	labels := []string{"All types"}
	for _, t := range model.AllNodeTypes {
		labels = append(labels, kindLabel(t))
	}
	f := &layerSearch{s: s, field: newLayerQuery(), filter: theme.Select(labels...)}
	f.field.OnKeys(f.keyPressed, key.NameEscape, key.NameDownArrow, key.NameUpArrow)
	f.field.Submit(func(query string) {
		f.refresh(query)
		f.accept(max(0, f.list.FocusedIndex()))
	})
	f.closeButton = widgets.NewIconButton("close", "Close search (Esc)", f.close).Size(24)
	f.list = f.newResults().ClickFocusesRow(false).OnFocusChange(f.preview).OnActivate(f.accept)
	f.list.OnKey(func(key.Event, int) { f.close() }, key.NameEscape)
	s.Editor.OnReplace(f.close)
	return f
}

func (f *layerSearch) close() {
	f.open = false
	f.field.Blur()
	f.field.SetText("")
	f.filter.SetSelected(0)
	f.matches = layerMatches{}
}

func (f *layerSearch) keyPressed(e key.Event) {
	if e.State != key.Press {
		return
	}
	if e.Name == key.NameEscape {
		f.close()
		return
	}
	if len(f.matches.results) == 0 {
		return
	}
	i := f.list.FocusedIndex() + 1
	if e.Name == key.NameUpArrow {
		i = f.list.FocusedIndex() - 1
	}
	f.list.SetFocusedIndex(max(0, min(i, len(f.matches.results)-1)))
}

func (f *layerSearch) preview(i int) {
	if i < 0 || i >= len(f.matches.results) {
		return
	}
	id := f.matches.results[i].ID
	f.s.Editor.Select(id)
	f.s.Canvas.ZoomToSelection()
}

func (f *layerSearch) accept(i int) {
	if i < 0 || i >= len(f.matches.results) {
		return
	}
	f.preview(i)
	f.close()
}

func (f *layerSearch) result(i int) giode.Element {
	if i >= len(f.matches.results) {
		return nil
	}
	n := f.matches.results[i]
	id, title, icon, hint := n.ID, n.Name, layerIcon(n), kindLabel(n.Type)
	if n.Hidden {
		hint += " · Hidden"
	}
	if parent := n.Parent(); parent != nil {
		hint += " · " + parent.Name
	}
	selected := f.s.Editor.IsSelected(id)
	row := giode.Keyed("layer-match", id, newAssetButton)
	return row.Focusable(false).Label(title).Content(func(st giode.PressState) giode.Element {
		bg := "transparent"
		if selected {
			bg = "theme.active"
		} else if st.Hovered {
			bg = "theme.hover"
		}
		return assetTileView(bg, icon, title, hint)
	}).OnPrimaryClick(func(giode.ClickEvent) {
		if f.list.FocusedIndex() == i {
			f.preview(i)
		} else {
			f.list.SetFocusedIndex(i)
		}
	}).OnDoubleClick(func(giode.ClickEvent) { f.accept(i) })
}

func (f *layerSearch) count() int { return len(f.matches.results) }

func (f *layerSearch) refresh(query string) {
	var kind model.NodeType
	if i := f.filter.Selected(); i > 0 {
		kind = model.AllNodeTypes[i-1]
	}
	if f.matches.update(f.s.Editor.Page(), query, kind) {
		f.list.SetFocusedIndex(-1)
		f.list.ScrollToIndex(0, virtuallist.AlignStart)
	}
}

func (f *layerSearch) Layout(gtx giode.Context) giode.Dimensions {
	f.refresh(f.field.Text())
	label := strconv.Itoa(f.count()) + " results"
	if f.count() == 1 {
		label = "1 result"
	}
	return f.view(label).Layout(gtx)
}
