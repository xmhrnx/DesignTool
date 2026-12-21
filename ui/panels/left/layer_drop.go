package left

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/internal/model"
)

// layerID is the payload of a dragged layers-panel row.
type layerID string

// flatRow is one visible row of the layers tree, in list order.
type flatRow struct {
	n     *model.Node
	depth int
}

// flatten lists the visible rows (topmost layer first), following which
// rows are expanded.
func (t *LayersTree) flatten() {
	prev := t.rows
	t.rows = t.rows[:0]
	var walk func(list []giode.TreeNode, depth int)
	walk = func(list []giode.TreeNode, depth int) {
		for _, node := range list {
			n := node.(*layerNode)
			n.index = len(t.rows)
			t.rows = append(t.rows, flatRow{n.n, depth})
			if n.HasChildren() && t.tree.Expanded(n.Key()) {
				walk(n.Children(), depth+1)
			}
		}
	}
	walk(t.roots(), 0)
	if len(t.rows) < len(prev) {
		clear(prev[len(t.rows):])
	}
}

// dropAt moves a layer to list slot k: under an expanded container's
// row it becomes that container's top child, otherwise it goes just
// below the row above the slot, beside it.
func (t *LayersTree) dropAt(id string, k int) {
	e := t.s.Editor
	n := e.Node(id)
	if n == nil {
		return
	}
	if k <= 0 || len(t.rows) == 0 {
		t.s.Error(e.MoveTo([]string{id}, nil, -1))
		return
	}
	above := t.rows[min(k, len(t.rows))-1]
	if k < len(t.rows) && t.rows[k].depth > above.depth && above.n.Type.IsContainer() {
		t.s.Error(e.MoveTo([]string{id}, above.n, -1))
		return
	}
	parent := above.n.Parent()
	siblings := e.Doc.Siblings(above.n)
	idx := model.IndexOf(siblings, above.n)
	t.s.Error(e.MoveTo([]string{id}, parent, idx))
}
