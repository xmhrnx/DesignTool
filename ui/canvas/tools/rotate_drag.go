package tools

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// rotateDrag turns one layer around its center.
type rotateDrag struct {
	env    Env
	node   *model.Node
	center geom.Vec
	from   float64
	start  float64
}

func newRotateDrag(env Env, n *model.Node, p Pointer) *rotateDrag {
	c := n.WorldTransform().Apply(geom.Vec{X: n.W / 2, Y: n.H / 2})
	env.Editor().Begin("Rotate")
	return &rotateDrag{env: env, node: n, center: c, from: angle(c, p.Doc), start: n.Rotation}
}

func angle(c, p geom.Vec) float64 { return math.Atan2(p.Y-c.Y, p.X-c.X) * 180 / math.Pi }

func (d *rotateDrag) move(p Pointer) {
	a := d.start + angle(d.center, p.Doc) - d.from
	if p.Shift {
		a = math.Round(a/15) * 15
	}
	e := d.env.Editor()
	e.Rotate([]string{d.node.ID}, a)
	e.Flush()
}

func (d *rotateDrag) end(Pointer) { d.env.Editor().Commit() }

func (d *rotateDrag) cancel() {
	e := d.env.Editor()
	e.Commit()
	e.Undo()
}
