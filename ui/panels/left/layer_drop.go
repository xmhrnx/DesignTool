package left

import (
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
	t.rows = t.rows[:0]
	t.index = map[string]int{}
	var walk func(list []*model.Node, depth int)
	walk = func(list []*model.Node, depth int) {
		for i := len(list) - 1; i >= 0; i-- {
			n := list[i]
			t.index[n.ID] = len(t.rows)
			t.rows = append(t.rows, flatRow{n, depth})
			if len(n.Children) > 0 && t.tree.Expanded(n.ID) {
				walk(n.Children, depth+1)
			}
		}
	}
	walk(t.s.Editor.Page().Children, 0)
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
