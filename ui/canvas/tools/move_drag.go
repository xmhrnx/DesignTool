package tools

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// moveDrag moves the selection with snapping. Released over another
// frame, the layers move into it; inside auto layout they reorder.
type moveDrag struct {
	env     Env
	nodes   []*model.Node
	start   geom.Vec
	box     geom.Rect
	moved   geom.Vec // applied so far
	targets snapTargets
	auto    bool // the layers sit in an auto layout parent
}

func newMoveDrag(env Env, p Pointer) *moveDrag {
	e := env.Editor()
	e.Begin("Move")
	if p.Alt {
		e.Duplicate(0, 0)
	}
	nodes := e.TopLevelSelection()
	d := &moveDrag{env: env, nodes: nodes, start: p.Doc}
	for _, n := range nodes {
		d.box = d.box.Union(n.WorldBounds())
		if n.InAutoLayout() {
			d.auto = true
		}
	}
	d.targets = collectTargets(e.Page(), nodes)
	return d
}

func (d *moveDrag) move(p Pointer) {
	total := p.Doc.Sub(d.start)
	if p.Shift {
		if math.Abs(total.X) > math.Abs(total.Y) {
			total.Y = 0
		} else {
			total.X = 0
		}
	}
	total = total.Round()
	f := d.env.Feedback()
	f.Guides = nil
	if !p.Mod && !d.auto {
		snap, guides := d.targets.snap(d.box.Offset(total), 6/d.env.Viewport().Scale())
		total = total.Add(snap)
		f.Guides = guides
	}
	step := total.Sub(d.moved)
	d.moved = total
	e := d.env.Editor()
	ids := make([]string, len(d.nodes))
	for i, n := range d.nodes {
		ids[i] = n.ID
	}
	if !d.auto {
		e.MoveBy(ids, step.X, step.Y)
		e.Flush()
	}
	d.showDrop(p)
}

// showDrop highlights where a release would put the layers.
func (d *moveDrag) showDrop(p Pointer) {
	f := d.env.Feedback()
	f.DropInto, f.Insert = nil, nil
	target, idx := d.dropTarget(p)
	if target == nil {
		return
	}
	if target != d.nodes[0].Parent() {
		f.DropInto = target
	}
	if target.HasAutoLayout() {
		f.Insert = insertLine(target, idx)
	}
}

// dropTarget finds the container under the pointer and, for auto
// layout, the insertion index.
func (d *moveDrag) dropTarget(p Pointer) (*model.Node, int) {
	ex := map[*model.Node]bool{}
	for _, n := range d.nodes {
		ex[n] = true
	}
	target := containerAt(d.env.Editor().Page(), p.Doc, ex)
	if target == nil {
		return nil, -1
	}
	if !target.HasAutoLayout() {
		return target, -1
	}
	return target, insertIndex(target, p.Doc, ex)
}

// insertIndex is where along an auto layout frame's main axis p falls.
func insertIndex(f *model.Node, p geom.Vec, ex map[*model.Node]bool) int {
	horizontal := f.Layout.Mode == model.LayoutHorizontal
	for i, c := range f.Children {
		if ex[c] || c.LayoutChild.Absolute || c.Hidden {
			continue
		}
		b := c.WorldBounds()
		mid := b.Center()
		if (horizontal && p.X < mid.X) || (!horizontal && p.Y < mid.Y) {
			return i
		}
	}
	return len(f.Children)
}

// insertLine is the indicator drawn at an insertion index.
func insertLine(f *model.Node, idx int) *[2]geom.Vec {
	fb := f.WorldBounds()
	horizontal := f.Layout.Mode == model.LayoutHorizontal
	var at float64
	switch {
	case idx < len(f.Children):
		b := f.Children[idx].WorldBounds()
		at = b.Y - f.Layout.Gap/2
		if horizontal {
			at = b.X - f.Layout.Gap/2
		}
	case len(f.Children) > 0:
		b := f.Children[len(f.Children)-1].WorldBounds()
		at = b.Max().Y + f.Layout.Gap/2
		if horizontal {
			at = b.Max().X + f.Layout.Gap/2
		}
	default:
		at = fb.Y + f.Layout.Padding.Top
		if horizontal {
			at = fb.X + f.Layout.Padding.Left
		}
	}
	if horizontal {
		return &[2]geom.Vec{{X: at, Y: fb.Y + 4}, {X: at, Y: fb.Max().Y - 4}}
	}
	return &[2]geom.Vec{{X: fb.X + 4, Y: at}, {X: fb.Max().X - 4, Y: at}}
}

func (d *moveDrag) end(p Pointer) {
	e := d.env.Editor()
	f := d.env.Feedback()
	target, idx := d.dropTarget(p)
	ids := make([]string, len(d.nodes))
	for i, n := range d.nodes {
		ids[i] = n.ID
	}
	parent := d.nodes[0].Parent()
	switch {
	case target != nil && target.HasAutoLayout():
		_ = e.MoveTo(ids, target, idx)
	case target != parent && !d.auto:
		_ = e.MoveTo(ids, target, -1)
	case target == nil && d.auto && d.moved.Len() > 0:
		_ = e.MoveTo(ids, nil, -1)
	}
	f.Guides, f.DropInto, f.Insert = nil, nil, nil
	e.Commit()
}

func (d *moveDrag) cancel() {
	f := d.env.Feedback()
	f.Guides, f.DropInto, f.Insert = nil, nil, nil
	e := d.env.Editor()
	e.Commit()
	e.Undo()
}
