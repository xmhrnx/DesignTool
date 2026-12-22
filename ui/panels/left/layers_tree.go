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
	s         *session.Session
	tree      *treeview.Tree
	cache     layerList
	renaming  string
	rename    *widgets.TextField
	shown     string // selection last revealed
	page      *model.Page
	rows      []flatRow
	rowsDirty bool
	syncing   bool
	drop      *giode.DropTargetElement
	menu      *menu.Menu
}

// NewLayersTree builds the tree once.
func NewLayersTree(s *session.Session, m *menu.Menu) *LayersTree {
	t := &LayersTree{s: s, menu: m}
	t.reset()
	s.Editor.OnReplace(t.reset)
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
	return t.cache.list(t.page.Children, t.page.Rev())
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
	if n := t.s.Editor.Node(t.s.Editor.FirstSelectedID()); n != nil {
		t.startRename(n)
	}
}

func (t *LayersTree) renameField(*model.Node) giode.Element { return t.rename }

// reset releases layer references even if a different tab is open.
func (t *LayersTree) reset() {
	t.cache = layerList{}
	t.tree = t.newTree().OnExpand(t.expansionChanged).OnCollapse(t.expansionChanged)
	t.page, t.rows = nil, nil
	t.renaming, t.shown = "", ""
}

func (t *LayersTree) expansionChanged(giode.TreeNode) { t.rowsDirty = true }

// Layout draws the tree, keeping it in step with the canvas selection.
func (t *LayersTree) Layout(gtx giode.Context) giode.Dimensions {
	page := t.s.Editor.Page()
	// An empty page skips TreeView.Layout. Drop its previous internal row
	// references here instead of retaining the last populated layout.
	if page != t.page || (len(page.Children) == 0 && len(t.rows) > 0) {
		if t.page != nil {
			t.reset()
		}
		t.page = page
		t.rowsDirty = true
	}
	if t.cache.rev != page.Rev() || len(t.cache.rows) != len(page.Children) {
		t.rowsDirty = true
	}
	if t.renaming != "" && !t.rename.Input().Focused() && t.s.Editor.Node(t.renaming) == nil {
		t.renaming = ""
	}
	first := t.s.Editor.FirstSelectedID()
	t.syncing = true
	switch {
	case first == "" && t.shown != "":
		t.shown = ""
		t.tree.Select(nil)
	case first != "" && first != t.shown:
		t.shown = first
		t.tree.Reveal(first)
	}
	t.syncing = false
	if t.rowsDirty {
		t.flatten()
		t.rowsDirty = false
	}
	if len(page.Children) == 0 {
		return t.panelEmpty().Layout(gtx)
	}
	return t.drop.Layout(gtx)
}

// row wraps a layer's row so it can be dragged to another place in
// the tree and right-clicked for the layer menu.
func (t *LayersTree) row(layer *layerNode, st giode.TreeRowState) giode.Element {
	id := layer.n.ID
	r := giode.Keyed("layer-row", id, func() *rowHandle { return t.newRowHandle(id) })
	r.content = layerRow(t.s, t, layer.n, st)
	return r.listItem(layer.index)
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
	return t.row(n.(*layerNode), st)
}

func (t *LayersTree) selectNode(n giode.TreeNode) {
	// TreeView.Reveal calls OnSelect even when the canvas is synchronizing
	// its selection. A multi-selection must survive revealing its first row.
	if t.syncing {
		return
	}
	id := n.(*layerNode).n.ID
	t.shown = id
	if !t.s.Editor.IsSelected(id) || t.s.Editor.SelectionCount() > 1 {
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
