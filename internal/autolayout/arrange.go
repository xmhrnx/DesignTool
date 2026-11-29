package autolayout

import (
	"math"

	"designtool/internal/model"
)

// axis reads and writes one axis of a node's box.
type axis struct{ horizontal bool }

func (a axis) pos(n *model.Node) float64 {
	if a.horizontal {
		return n.X
	}
	return n.Y
}

func (a axis) size(n *model.Node) float64 {
	if a.horizontal {
		return n.W
	}
	return n.H
}

func (a axis) sizing(n *model.Node) model.Sizing {
	if a.horizontal {
		return n.LayoutChild.SizingH
	}
	return n.LayoutChild.SizingV
}

func (a axis) clamp(n *model.Node, v float64) float64 {
	lo, hi := n.LayoutChild.MinH, n.LayoutChild.MaxH
	if a.horizontal {
		lo, hi = n.LayoutChild.MinW, n.LayoutChild.MaxW
	}
	if hi > 0 {
		v = math.Min(v, hi)
	}
	return math.Max(v, lo)
}

// line is one row (or column) of children in an auto layout frame.
type line struct {
	kids  []*model.Node
	main  float64 // children's main sizes plus gaps
	cross float64 // tallest child
}

// arrange sizes fill children, places every child and hugs the frame.
func (p *Pass) arrange(n *model.Node) {
	l := n.Layout
	main := axis{l.Mode == model.LayoutHorizontal}
	cross := axis{!main.horizontal}
	padMainStart, padMainEnd, padCrossStart, padCrossEnd := l.Padding.Left, l.Padding.Right, l.Padding.Top, l.Padding.Bottom
	if !main.horizontal {
		padMainStart, padMainEnd, padCrossStart, padCrossEnd = l.Padding.Top, l.Padding.Bottom, l.Padding.Left, l.Padding.Right
	}
	hugMain := main.sizing(n) == model.SizingHug
	hugCross := cross.sizing(n) == model.SizingHug
	availMain := main.size(n) - padMainStart - padMainEnd
	availCross := cross.size(n) - padCrossStart - padCrossEnd

	var kids []*model.Node
	for _, c := range n.Children {
		if !c.Hidden && !c.LayoutChild.Absolute {
			kids = append(kids, c)
		}
	}
	gap := l.Gap
	if l.PrimaryAlign == model.AlignSpaceBetween {
		gap = 0
	}
	// Only rows wrap, as in CSS flex-wrap on a row.
	wrap := l.Wrap && main.horizontal

	lines := p.breakLines(kids, main, availMain, gap, wrap && !hugMain)
	for i := range lines {
		p.fillMain(&lines[i], main, cross, availMain, gap, hugMain)
	}
	if !wrap {
		for _, c := range kids {
			if (cross.sizing(c) == model.SizingFill || l.CounterAlign == model.AlignStretch) && !hugCross {
				p.setSize(c, cross, cross.clamp(c, availCross))
			}
		}
		lines[0].cross = 0
		for _, c := range kids {
			lines[0].cross = math.Max(lines[0].cross, cross.size(c))
		}
	}

	// Hug: the frame takes the size of its content.
	contentMain, contentCross := 0.0, 0.0
	for i, ln := range lines {
		contentMain = math.Max(contentMain, ln.main)
		contentCross += ln.cross
		if i > 0 {
			contentCross += l.CounterGap
		}
	}
	if hugMain {
		availMain = contentMain
		p.setSize(n, main, main.clamp(n, contentMain+padMainStart+padMainEnd))
	}
	if hugCross {
		availCross = contentCross
		p.setSize(n, cross, cross.clamp(n, contentCross+padCrossStart+padCrossEnd))
	}

	crossCursor := padCrossStart
	if wrap && len(lines) > 0 {
		crossCursor += alignOffset(l.CounterAlign, availCross-contentCross)
	}
	for _, ln := range lines {
		p.placeLine(ln, main, cross, l, wrap, padMainStart, crossCursor, availMain, availCross)
		crossCursor += ln.cross + l.CounterGap
	}
}

func (p *Pass) breakLines(kids []*model.Node, main axis, avail, gap float64, wrap bool) []line {
	lines := []line{{}}
	for _, c := range kids {
		cur := &lines[len(lines)-1]
		size := main.size(c)
		if wrap && len(cur.kids) > 0 && cur.main+gap+size > avail+0.01 {
			lines = append(lines, line{})
			cur = &lines[len(lines)-1]
		}
		if len(cur.kids) > 0 {
			cur.main += gap
		}
		cur.kids = append(cur.kids, c)
		cur.main += size
	}
	return lines
}

// fillMain shares the line's free main-axis space among fill children.
func (p *Pass) fillMain(ln *line, main, cross axis, avail, gap float64, hug bool) {
	var fills []*model.Node
	fixed := 0.0
	for i, c := range ln.kids {
		if i > 0 {
			fixed += gap
		}
		if main.sizing(c) == model.SizingFill && !hug {
			fills = append(fills, c)
			continue
		}
		fixed += main.size(c)
	}
	if len(fills) > 0 {
		share := math.Max(0, (avail-fixed)/float64(len(fills)))
		for _, c := range fills {
			p.setSize(c, main, main.clamp(c, share))
		}
	}
	ln.main, ln.cross = 0, 0
	for i, c := range ln.kids {
		if i > 0 {
			ln.main += gap
		}
		ln.main += main.size(c)
		ln.cross = math.Max(ln.cross, cross.size(c))
	}
}

func (p *Pass) placeLine(ln line, main, cross axis, l *model.AutoLayout, wrap bool, padMain, crossStart, availMain, availCross float64) {
	free := availMain - ln.main
	cursor := padMain + alignOffset(l.PrimaryAlign, free)
	gap := l.Gap
	if l.PrimaryAlign == model.AlignSpaceBetween {
		gap = 0
		if len(ln.kids) > 1 {
			gap = math.Max(0, free) / float64(len(ln.kids)-1)
		}
		cursor = padMain
	}
	lineCross := ln.cross
	if !wrap {
		lineCross = availCross
	}
	for _, c := range ln.kids {
		cp := crossStart + alignOffset(l.CounterAlign, lineCross-cross.size(c))
		x, y := cursor, cp
		if !main.horizontal {
			x, y = cp, cursor
		}
		p.set(c, math.Round(x*100)/100, math.Round(y*100)/100, c.W, c.H)
		cursor += main.size(c) + gap
	}
}

// setSize changes one axis of a node, re-measuring wrapped text and
// re-arranging nested auto layout frames that changed size.
func (p *Pass) setSize(n *model.Node, a axis, v float64) {
	if a.size(n) == v {
		return
	}
	w, h := n.W, n.H
	if a.horizontal {
		w = v
	} else {
		h = v
	}
	p.set(n, n.X, n.Y, w, h)
	if n.Type == model.TypeText && n.Text != nil && a.horizontal && p.Measure != nil {
		if n.Text.AutoResize == model.TextAutoWidth || n.Text.AutoResize == "" {
			n.Text.AutoResize = model.TextAutoHeight
		}
		if n.Text.AutoResize == model.TextAutoHeight {
			_, th := p.Measure.Measure(n.Text.Characters, n.Text.Style, n.W)
			p.set(n, n.X, n.Y, n.W, th)
		}
	}
	if n.HasAutoLayout() {
		p.layoutFrame(n)
	}
}

func alignOffset(a model.LayoutAlign, free float64) float64 {
	switch a {
	case model.AlignCenter:
		return free / 2
	case model.AlignEnd:
		return free
	}
	return 0
}
