package model

// Walk calls fn for n and every descendant, depth first. Returning false
// from fn skips the node's children.
func Walk(n *Node, fn func(*Node) bool) {
	if !fn(n) {
		return
	}
	for _, c := range n.Children {
		Walk(c, fn)
	}
}

// WalkAll walks each node of nodes.
func WalkAll(nodes []*Node, fn func(*Node) bool) {
	for _, n := range nodes {
		Walk(n, fn)
	}
}

// IndexOf returns the position of n among its parent's children (or in
// list for top-level layers), -1 when absent.
func IndexOf(list []*Node, n *Node) int {
	for i, c := range list {
		if c == n {
			return i
		}
	}
	return -1
}

// IsAncestor reports whether a contains d somewhere below it.
func IsAncestor(a, d *Node) bool {
	for p := d.parent; p != nil; p = p.parent {
		if p == a {
			return true
		}
	}
	return false
}

// LinkParents sets the parent pointers of every node below the roots.
func LinkParents(roots []*Node) {
	for _, r := range roots {
		r.parent = nil
		linkChildren(r)
	}
}

func linkChildren(n *Node) {
	for _, c := range n.Children {
		c.parent = n
		linkChildren(c)
	}
}

// SetParent sets the parent pointer only; callers keep Children in sync.
func (n *Node) SetParent(p *Node) { n.parent = p }

// Depth is the number of ancestors.
func (n *Node) Depth() int {
	d := 0
	for p := n.parent; p != nil; p = p.parent {
		d++
	}
	return d
}

// Path returns the node's ancestors from the root down, itself included.
func (n *Node) Path() []*Node {
	var out []*Node
	for p := n; p != nil; p = p.parent {
		out = append([]*Node{p}, out...)
	}
	return out
}
