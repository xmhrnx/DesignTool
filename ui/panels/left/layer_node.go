// Package left is the left side panel: pages, layers, assets and kit.
package left

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/internal/model"
)

// layerNode adapts a layer to giode's TreeView. Box the key once since
// TreeView asks for it twice per expanded row per frame, even off screen.
type layerNode struct {
	n     *model.Node
	key   any
	index int
	kids  layerList
}

// Each sibling list owns its adapters. Removing a subtree drops its child
// lists without walking a document-wide map of previously visited layers.
type layerList struct {
	rev  uint64
	rows []giode.TreeNode
}

// list presents the top of the stack first, like the canvas.
func (l *layerList) list(kids []*model.Node, rev uint64) []giode.TreeNode {
	if l.rev == rev && len(l.rows) == len(kids) {
		return l.rows
	}
	l.rev = rev
	if cap(l.rows) < len(kids) || cap(l.rows) > max(64, 2*len(kids)) {
		l.rows = make([]giode.TreeNode, len(kids))
	} else {
		if len(l.rows) > len(kids) {
			clear(l.rows[len(kids):])
		}
		l.rows = l.rows[:len(kids)]
	}
	for i := range kids {
		n := kids[len(kids)-1-i]
		if prev, ok := l.rows[i].(*layerNode); !ok || prev.n != n {
			l.rows[i] = &layerNode{n: n, key: n.ID}
		} else if len(prev.kids.rows) > 0 && prev.kids.rev != n.Rev() {
			// An edited, collapsed parent might no longer have children.
			prev.kids.list(n.Children, n.Rev())
		}
	}
	return l.rows
}

func (l *layerNode) Key() any                   { return l.key }
func (l *layerNode) Children() []giode.TreeNode { return l.kids.list(l.n.Children, l.n.Rev()) }
func (l *layerNode) HasChildren() bool          { return len(l.n.Children) > 0 }
func (l *layerNode) Label() string              { return l.n.Name }
