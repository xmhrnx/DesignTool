package left

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/giode/v2/ui/components/treeview"

	"designtool/internal/model"
	"designtool/ui/session"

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
	rows     []flatRow
	index    map[string]int
	drop     *giode.DropTargetElement
	menu     *menu.Menu
}

// NewLayersTree builds the tree once.
func NewLayersTree(s *session.Session, m *menu.Menu) *LayersTree {
	t := &LayersTree{s: s, cache: newNodeCache(), menu: m}
	t.tree = t.newTree()
	t.drop = t.newDropTarget()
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
		return t.panelEmpty().Layout(gtx)
	}
	t.flatten()
	return t.drop.Layout(gtx)
}

// row wraps a layer's row so it can be dragged to another place in
// the tree and right-clicked for the layer menu.
func (t *LayersTree) row(n *model.Node, st giode.TreeRowState) giode.Element {
	id := n.ID
	r := giode.Keyed("layer-row", id, func() *rowHandle { return t.newRowHandle(id) })
	r.content = layerRow(t.s, t, n, st)
	return r.listItem(t.index[id])
}

// rowHandle holds a row's drag and press state between frames.
type rowHandle struct {
	drag    *giode.DraggableElement
	press   *giode.PressableElement
	content giode.Element
}

func (t *LayersTree) newRowHandle(id string) *rowHandle {
	r := &rowHandle{}
	r.press = r.newPressable().OnSecondaryClick(func(e giode.ClickEvent) {
		if !t.s.Editor.IsSelected(id) {
			t.s.Editor.Select(id)
		}
		t.menu.OpenAtClick(e)
	})
	r.drag = r.newDrag(layerID(id))
	return r
}

func (t *LayersTree) drawNode(n giode.TreeNode, st giode.TreeRowState) giode.Element {
	return t.row(n.(*layerNode).n, st)
}

func (t *LayersTree) selectNode(n giode.TreeNode) {
	id := n.(*layerNode).n.ID
	t.shown = id
	if !t.s.Editor.IsSelected(id) || len(t.s.Editor.Selection()) > 1 {
		t.s.Editor.Select(id)
	}
}

func (t *LayersTree) activateNode(n giode.TreeNode) { t.startRename(n.(*layerNode).n) }

func (t *LayersTree) dropLayer(e giode.DropEvent) {
	if id, ok := giode.DragPayload[layerID](e.Payload); ok {
		t.dropAt(string(id), e.Index)
	}
}

func (t *LayersTree) dropContent(giode.DropState) giode.Element  { return t.tree }
func (r *rowHandle) pressContent(giode.PressState) giode.Element { return r.content }
func (r *rowHandle) dragContent(giode.DragState) giode.Element   { return r.press }
