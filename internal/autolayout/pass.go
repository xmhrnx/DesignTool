package autolayout

import (
	"math"

	"designtool/internal/model"
)

// Pass runs layout over subtrees. Before is called with a node right
// before the pass changes it, so the editor can record undo state.
type Pass struct {
	Measure Measurer
	Before  func(*model.Node)
}

// Run lays out n and everything inside it: text sizes, auto layout
// frames and groups, children first.
func (p *Pass) Run(n *model.Node) {
	for _, c := range n.Children {
		p.Run(c)
	}
	switch {
	case n.Type == model.TypeText:
		p.sizeText(n)
	case n.HasAutoLayout():
		p.layoutFrame(n)
	case n.Type == model.TypeGroup:
		p.fitGroup(n)
	}
}

// set changes a node's box when it differs, recording it first.
func (p *Pass) set(n *model.Node, x, y, w, h float64) {
	if n.X == x && n.Y == y && n.W == w && n.H == h {
		return
	}
	if p.Before != nil {
		p.Before(n)
	}
	n.X, n.Y, n.W, n.H = x, y, w, h
}

func (p *Pass) sizeText(n *model.Node) {
	if n.Text == nil || p.Measure == nil {
		return
	}
	switch n.Text.AutoResize {
	case model.TextAutoWidth, "":
		w, h := p.Measure.Measure(n.Text.Characters, n.Text.Style, 0)
		p.set(n, n.X, n.Y, math.Max(w, 1), h)
	case model.TextAutoHeight:
		_, h := p.Measure.Measure(n.Text.Characters, n.Text.Style, n.W)
		p.set(n, n.X, n.Y, n.W, h)
	}
}

// fitGroup makes a group's box the union of its children and moves the
// children so the group's origin stays at their top left.
func (p *Pass) fitGroup(g *model.Node) {
	if len(g.Children) == 0 {
		return
	}
	var minX, minY, maxX, maxY float64
	for i, c := range g.Children {
		b := c.LocalTransform().BoundsOf(c.Bounds().Offset(c.Bounds().Min().Mul(-1)))
		if i == 0 {
			minX, minY, maxX, maxY = b.X, b.Y, b.X+b.W, b.Y+b.H
			continue
		}
		minX, minY = math.Min(minX, b.X), math.Min(minY, b.Y)
		maxX, maxY = math.Max(maxX, b.X+b.W), math.Max(maxY, b.Y+b.H)
	}
	if minX != 0 || minY != 0 {
		for _, c := range g.Children {
			p.set(c, c.X-minX, c.Y-minY, c.W, c.H)
		}
	}
	p.set(g, g.X+minX, g.Y+minY, maxX-minX, maxY-minY)
}

// layoutFrame lays out an auto layout frame, a row, a column or a grid.
func (p *Pass) layoutFrame(n *model.Node) {
	if n.Layout.IsGrid() {
		p.arrangeGrid(n)
		return
	}
	p.arrange(n)
}
