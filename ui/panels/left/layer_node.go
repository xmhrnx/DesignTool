// Package left is the left side panel: pages, the layers tree, the
// component assets and the wireframe kit.
package left

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/internal/model"
)

// layerNode adapts a layer to giode's TreeView. Children are listed top
// of the stack first, as they appear on the canvas.
type layerNode struct {
	n     *model.Node
	cache *nodeCache
}

// nodeCache keeps adapters and child lists between frames.
type nodeCache struct {
	nodes map[*model.Node]*layerNode
	kids  map[*model.Node]cachedKids
}

type cachedKids struct {
	rev  uint64
	n    int
	list []giode.TreeNode
}

func newNodeCache() *nodeCache {
	return &nodeCache{nodes: map[*model.Node]*layerNode{}, kids: map[*model.Node]cachedKids{}}
}

func (c *nodeCache) wrap(n *model.Node) *layerNode {
	w := c.nodes[n]
	if w == nil {
		w = &layerNode{n: n, cache: c}
		c.nodes[n] = w
	}
	return w
}

// list returns the adapters of a child list, topmost first.
func (c *nodeCache) list(owner *model.Node, kids []*model.Node, rev uint64) []giode.TreeNode {
	if k, ok := c.kids[owner]; ok && k.rev == rev && k.n == len(kids) && owner != nil {
		return k.list
	}
	out := make([]giode.TreeNode, 0, len(kids))
	for i := len(kids) - 1; i >= 0; i-- {
		out = append(out, c.wrap(kids[i]))
	}
	if owner != nil {
		c.kids[owner] = cachedKids{rev: rev, n: len(kids), list: out}
	}
	return out
}

// reset drops everything after the document was replaced.
func (c *nodeCache) reset() {
	c.nodes = map[*model.Node]*layerNode{}
	c.kids = map[*model.Node]cachedKids{}
}

// Key identifies the row.
func (l *layerNode) Key() any { return l.n.ID }

// Children lists the layer's children.
func (l *layerNode) Children() []giode.TreeNode { return l.cache.list(l.n, l.n.Children, l.n.Rev()) }

// HasChildren reports whether the row expands.
func (l *layerNode) HasChildren() bool { return len(l.n.Children) > 0 }

// Label names the row for automation.
func (l *layerNode) Label() string { return l.n.Name }
