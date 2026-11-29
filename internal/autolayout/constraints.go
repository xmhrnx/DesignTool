package autolayout

import "designtool/internal/model"

// ApplyConstraints moves and resizes the children of a frame that went
// from oldW × oldH to its current size, following each child's
// constraints. Auto layout frames place their children themselves.
func (p *Pass) ApplyConstraints(n *model.Node, oldW, oldH float64) {
	if n.HasAutoLayout() || oldW <= 0 || oldH <= 0 || !n.Type.IsFrameLike() {
		return
	}
	for _, c := range n.Children {
		x, w := resolve(c.Constraints.H, c.X, c.W, oldW, n.W)
		y, h := resolve(c.Constraints.V, c.Y, c.H, oldH, n.H)
		if w == c.W && h == c.H {
			p.set(c, x, y, w, h)
			continue
		}
		cw, ch := c.W, c.H
		p.set(c, x, y, w, h)
		p.ApplyConstraints(c, cw, ch)
	}
}

func resolve(c model.Constraint, pos, size, oldParent, newParent float64) (float64, float64) {
	d := newParent - oldParent
	switch c {
	case model.ConstraintEnd:
		return pos + d, size
	case model.ConstraintCenter:
		return pos + d/2, size
	case model.ConstraintBoth:
		return pos, size + d
	case model.ConstraintScale:
		f := newParent / oldParent
		return pos * f, size * f
	}
	return pos, size
}
