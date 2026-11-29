package editor

import (
	"sort"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Alignment is an align or distribute command.
type Alignment int

// Alignments of the selection.
const (
	AlignLeft Alignment = iota
	AlignHCenter
	AlignRight
	AlignTop
	AlignVCenter
	AlignBottom
	DistributeH
	DistributeV
)

// Align lines up the selected layers with each other, or with their
// parent when one layer is selected.
func (e *Editor) Align(a Alignment) {
	sel := e.TopLevelSelection()
	if len(sel) == 0 {
		return
	}
	var box geom.Rect
	for _, n := range sel {
		box = box.Union(n.WorldBounds())
	}
	if len(sel) == 1 {
		p := sel[0].Parent()
		if p == nil {
			return
		}
		box = p.WorldBounds()
	}
	e.Begin("Align")
	defer e.Commit()
	if a == DistributeH || a == DistributeV {
		e.distribute(sel, a == DistributeH)
		return
	}
	for _, n := range sel {
		b := n.WorldBounds()
		var dx, dy float64
		switch a {
		case AlignLeft:
			dx = box.X - b.X
		case AlignHCenter:
			dx = box.Center().X - b.Center().X
		case AlignRight:
			dx = box.Max().X - b.Max().X
		case AlignTop:
			dy = box.Y - b.Y
		case AlignVCenter:
			dy = box.Center().Y - b.Center().Y
		case AlignBottom:
			dy = box.Max().Y - b.Max().Y
		}
		e.MoveBy([]string{n.ID}, dx, dy)
	}
}

// distribute spaces layers evenly between the outermost two.
func (e *Editor) distribute(sel []*model.Node, horizontal bool) {
	if len(sel) < 3 {
		return
	}
	pos := func(n *model.Node) (float64, float64) {
		b := n.WorldBounds()
		if horizontal {
			return b.X, b.W
		}
		return b.Y, b.H
	}
	sort.Slice(sel, func(i, j int) bool {
		a, _ := pos(sel[i])
		b, _ := pos(sel[j])
		return a < b
	})
	start, _ := pos(sel[0])
	lastPos, lastSize := pos(sel[len(sel)-1])
	total := 0.0
	for _, n := range sel {
		_, s := pos(n)
		total += s
	}
	gap := (lastPos + lastSize - start - total) / float64(len(sel)-1)
	cursor := start
	for _, n := range sel {
		p, s := pos(n)
		d := cursor - p
		if horizontal {
			e.MoveBy([]string{n.ID}, d, 0)
		} else {
			e.MoveBy([]string{n.ID}, 0, d)
		}
		cursor += s + gap
	}
}
