package left

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/components/treeview"

	"designtool/internal/model"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// LayersTree lists the current page's layers.
type LayersTree struct {
	s        *session.Session
	tree     *treeview.Tree
	cache    *nodeCache
	renaming string
	rename   *widgets.TextField
	shown    string // selection last revealed
	doc      *model.Document
}

// NewLayersTree builds the tree once.
func NewLayersTree(s *session.Session) *LayersTree {
	t := &LayersTree{s: s, cache: newNodeCache()}
	t.tree = giode.TreeView(t.roots, func(n giode.TreeNode, st giode.TreeRowState) giode.Element {
		return layerRow(s, t, n.(*layerNode).n, st)
	}, giode.Styles{Height: theme.RowHeight, BorderColor: "theme.active", Color: "theme.muted",
		ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}}).
		OnSelect(func(n giode.TreeNode) {
			id := n.(*layerNode).n.ID
			t.shown = id
			if !s.Editor.IsSelected(id) || len(s.Editor.Selection()) > 1 {
				s.Editor.Select(id)
			}
		}).
		OnActivate(func(n giode.TreeNode) { t.startRename(n.(*layerNode).n) })
	t.rename = widgets.NewTextField("Layer name", func() string {
		if n := s.Editor.Node(t.renaming); n != nil {
			return n.Name
		}
		return ""
	}, func(v string) {
		id := t.renaming
		t.renaming = ""
		if v != "" {
			s.Editor.Update(id, func(n *model.Node) {
				n.Name = v
				if n.Data == nil {
					n.Data = map[string]string{}
				}
				n.Data["customName"] = "1"
			}, "name", "data")
		}
	})
	return t
}

func (t *LayersTree) roots() []giode.TreeNode {
	return t.cache.list(nil, t.s.Editor.Page().Children, 0)
}

// startRename shows the name field on a row.
func (t *LayersTree) startRename(n *model.Node) {
	t.renaming = n.ID
	t.rename.Input().SetText(n.Name)
	t.rename.Input().Focus()
	t.rename.Input().SelectAll()
}

// RenameSelected renames the first selected layer.
func (t *LayersTree) RenameSelected() {
	if sel := t.s.Editor.SelectedNodes(); len(sel) > 0 {
		t.startRename(sel[0])
	}
}

func (t *LayersTree) renameField(*model.Node) giode.Element { return t.rename }

// Layout draws the tree, keeping it in step with the canvas selection.
func (t *LayersTree) Layout(gtx giode.Context) giode.Dimensions {
	if t.doc != t.s.Editor.Doc {
		t.doc = t.s.Editor.Doc
		t.cache.reset()
	}
	if t.renaming != "" && !t.rename.Input().Focused() && t.s.Editor.Node(t.renaming) == nil {
		t.renaming = ""
	}
	sel := t.s.Editor.Selection()
	switch {
	case len(sel) == 0 && t.shown != "":
		t.shown = ""
		t.tree.Select(nil)
	case len(sel) > 0 && sel[0] != t.shown:
		t.shown = sel[0]
		t.tree.Reveal(sel[0])
	}
	if len(t.s.Editor.Page().Children) == 0 {
		return widgets.Empty("Layers you add show here.").Layout(gtx)
	}
	return t.tree.Layout(gtx)
}
