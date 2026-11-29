package tools

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// snapTargets are the x and y lines a moving box snaps to.
type snapTargets struct {
	xs, ys []snapLine
}

// snapLine is one candidate line and the extent of the box it came from.
type snapLine struct {
	at       float64
	from, to float64
}

// collectTargets gathers edges and centers of the siblings of the moving
// layers and of their parent.
func collectTargets(page *model.Page, moving []*model.Node) snapTargets {
	var t snapTargets
	if len(moving) == 0 {
		return t
	}
	skip := map[*model.Node]bool{}
	for _, n := range moving {
		skip[n] = true
	}
	list := page.Children
	if p := moving[0].Parent(); p != nil {
		list = p.Children
		t.add(p.WorldBounds())
	}
	for _, n := range list {
		if !skip[n] && !n.Hidden {
			t.add(n.WorldBounds())
		}
	}
	for _, g := range page.Guides {
		if g.Vertical {
			t.xs = append(t.xs, snapLine{at: g.At, from: -1e7, to: 1e7})
		} else {
			t.ys = append(t.ys, snapLine{at: g.At, from: -1e7, to: 1e7})
		}
	}
	return t
}

func (t *snapTargets) add(b geom.Rect) {
	for _, x := range []float64{b.X, b.X + b.W/2, b.X + b.W} {
		t.xs = append(t.xs, snapLine{x, b.Y, b.Y + b.H})
	}
	for _, y := range []float64{b.Y, b.Y + b.H/2, b.Y + b.H} {
		t.ys = append(t.ys, snapLine{y, b.X, b.X + b.W})
	}
}

// snap returns how far to shift box so one of its edges or its center
// lines up with a target within tol, and guides to draw.
func (t snapTargets) snap(box geom.Rect, tol float64) (geom.Vec, []Guide) {
	var d geom.Vec
	var guides []Guide
	bestX, bestY := tol, tol
	var gx, gy *snapLine
	for _, v := range []float64{box.X, box.X + box.W/2, box.X + box.W} {
		for i := range t.xs {
			if diff := t.xs[i].at - v; math.Abs(diff) < bestX {
				bestX, d.X, gx = math.Abs(diff), diff, &t.xs[i]
			}
		}
	}
	for _, v := range []float64{box.Y, box.Y + box.H/2, box.Y + box.H} {
		for i := range t.ys {
			if diff := t.ys[i].at - v; math.Abs(diff) < bestY {
				bestY, d.Y, gy = math.Abs(diff), diff, &t.ys[i]
			}
		}
	}
	moved := box.Offset(d)
	if gx != nil {
		guides = append(guides, Guide{Vertical: true, At: gx.at, From: math.Min(gx.from, moved.Y), To: math.Max(gx.to, moved.Y+moved.H)})
	}
	if gy != nil {
		guides = append(guides, Guide{At: gy.at, From: math.Min(gy.from, moved.X), To: math.Max(gy.to, moved.X+moved.W)})
	}
	return d, guides
}
