package editor

import (
	"fmt"
	"math"

	"designtool/internal/geom"
	"designtool/internal/geom/boolean"
	"designtool/internal/model"
	"designtool/internal/shape"
)

// BooleanOps names the operations Boolean takes, for menus and agents.
var BooleanOps = map[string]boolean.Op{
	"union": boolean.Union, "subtract": boolean.Subtract,
	"intersect": boolean.Intersect, "exclude": boolean.Exclude,
}

// Boolean combines the selected layers' outlines into one vector layer
// that takes the bottom layer's place and look. Groups and frames take
// part through their shapes. The originals are removed.
func (e *Editor) Boolean(op boolean.Op) (*model.Node, error) {
	sel := e.TopLevelSelection()
	if len(sel) < 2 {
		return nil, fmt.Errorf("select two or more layers")
	}
	sel = e.bottomUp(sel)
	var shapes []boolean.Shape
	for _, n := range sel {
		p := worldOutline(n)
		if len(p) == 0 {
			continue
		}
		rule := boolean.NonZero
		if n.EvenOdd {
			rule = boolean.EvenOdd
		}
		shapes = append(shapes, boolean.Shape{Path: p, Rule: rule})
	}
	if len(shapes) < 2 {
		return nil, fmt.Errorf("select two or more shapes")
	}
	out, err := boolean.Apply(op, shapes, 0.05)
	if err != nil {
		return nil, err
	}
	base := sel[0]
	parent := base.Parent()
	toParent := geom.Identity
	if parent != nil {
		toParent = parent.WorldTransform().Invert()
	}
	local := out.Transform(toParent)
	b := local.TightBounds()

	e.Begin("Boolean")
	defer e.Commit()
	v := NewNode(model.TypeVector)
	v.Name = opName(op)
	v.Fills, v.Strokes, v.Effects = base.Fills, base.Strokes, base.Effects
	v.Opacity, v.BlendMode = base.Opacity, base.BlendMode
	v.FillStyleID, v.EffectStyleID = base.FillStyleID, base.EffectStyleID
	v.X, v.Y, v.W, v.H = b.X, b.Y, math.Max(b.W, 1), math.Max(b.H, 1)
	v.PathData = local.Transform(geom.Translate(-b.X, -b.Y)).String()
	idx := model.IndexOf(e.Doc.Siblings(base), base)
	if _, err := e.Insert(parent, idx, v); err != nil {
		return nil, err
	}
	ids := make([]string, len(sel))
	for i, n := range sel {
		ids[i] = n.ID
	}
	e.Delete(ids...)
	e.Select(v.ID)
	return v, nil
}

// bottomUp orders layers by paint order, bottom first.
func (e *Editor) bottomUp(ns []*model.Node) []*model.Node {
	order := map[string]int{}
	i := 0
	model.WalkAll(e.Page().Children, func(n *model.Node) bool { order[n.ID] = i; i++; return true })
	out := append([]*model.Node(nil), ns...)
	for a := 1; a < len(out); a++ {
		for b := a; b > 0 && order[out[b].ID] < order[out[b-1].ID]; b-- {
			out[b], out[b-1] = out[b-1], out[b]
		}
	}
	return out
}

// worldOutline is the outline of n, or of the visible shapes inside it,
// in page coordinates.
func worldOutline(n *model.Node) geom.Path {
	if n.Hidden {
		return nil
	}
	if p := shape.Outline(n, 0); len(p) > 0 && !shape.IsOpenPath(n) {
		if n.Type.IsContainer() && len(n.Children) > 0 && len(n.Fills) == 0 {
			// A frame without fills contributes its contents only.
		} else {
			return p.Transform(n.WorldTransform())
		}
	}
	var out geom.Path
	for _, c := range n.Children {
		out = append(out, worldOutline(c)...)
	}
	return out
}

func opName(op boolean.Op) string {
	for k, v := range BooleanOps {
		if v == op {
			return string(k[0]-32) + k[1:]
		}
	}
	return "Boolean"
}
