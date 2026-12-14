package agent

import (
	"fmt"

	"designtool/internal/editor"
	"designtool/internal/spec"
)

type selectArgs struct {
	IDs []string `json:"ids" description:"layer IDs; empty clears the selection"`
}

type booleanArgs struct {
	IDs []string `json:"ids" description:"two or more layers, in any order; the bottom one gives the result its look"`
	Op  string   `json:"op" description:"union, subtract (later layers cut the bottom one), intersect or exclude"`
}

type groupArgs struct {
	IDs     []string `json:"ids"`
	AsFrame bool     `json:"asFrame,omitempty" description:"wrap in a frame instead of a group"`
}

type duplicateArgs struct {
	IDs []string `json:"ids"`
	DX  float64  `json:"dx,omitempty"`
	DY  float64  `json:"dy,omitempty"`
}

type alignArgs struct {
	IDs   []string `json:"ids"`
	Align string   `json:"align" enum:"left,center,right,top,middle,bottom,distribute-h,distribute-v"`
}

type reorderArgs struct {
	IDs   []string `json:"ids"`
	Order string   `json:"order" enum:"forward,backward,front,back"`
}

type moveArgs struct {
	IDs    []string `json:"ids"`
	Parent string   `json:"parent,omitempty" description:"new container ID; page top level when empty"`
	Index  *int     `json:"index,omitempty"`
}

type nudgeArgs struct {
	IDs []string `json:"ids"`
	DX  float64  `json:"dx"`
	DY  float64  `json:"dy"`
}

type rotateArgs struct {
	IDs     []string `json:"ids"`
	Degrees float64  `json:"degrees" description:"absolute rotation, clockwise"`
}

var alignments = map[string]editor.Alignment{
	"left": editor.AlignLeft, "center": editor.AlignHCenter, "right": editor.AlignRight,
	"top": editor.AlignTop, "middle": editor.AlignVCenter, "bottom": editor.AlignBottom,
	"distribute-h": editor.DistributeH, "distribute-v": editor.DistributeV,
}

var orders = map[string]editor.ZOrder{
	"forward": editor.BringForward, "backward": editor.SendBackward,
	"front": editor.BringToFront, "back": editor.SendToBack,
}

func (t *tools) structureTools() {
	add(t, "select", "Selects layers in the app (switches page if needed).", func(e *editor.Editor, in selectArgs) (any, error) {
		e.Select(in.IDs...)
		return e.Selection(), nil
	})
	add(t, "get_selection", "Returns the selected layers in spec form.", func(e *editor.Editor, _ struct{}) (any, error) {
		var out []spec.Node
		for _, n := range e.SelectedNodes() {
			out = append(out, spec.Describe(n, 1))
		}
		return out, nil
	})
	add(t, "move_layers", "Moves layers into another container (or the page top level) at an index, keeping their page position.",
		func(e *editor.Editor, in moveArgs) (any, error) {
			parent, err := container(e, in.Parent)
			if err != nil {
				return nil, err
			}
			idx := -1
			if in.Index != nil {
				idx = *in.Index
			}
			return "moved", e.MoveTo(in.IDs, parent, idx)
		})
	add(t, "nudge", "Moves layers by dx, dy page units.", func(e *editor.Editor, in nudgeArgs) (any, error) {
		e.MoveBy(in.IDs, in.DX, in.DY)
		return "moved", nil
	})
	add(t, "rotate", "Sets the rotation of layers.", func(e *editor.Editor, in rotateArgs) (any, error) {
		e.Rotate(in.IDs, in.Degrees)
		return "rotated", nil
	})
	add(t, "duplicate", "Copies layers next to the originals; returns the new IDs.", func(e *editor.Editor, in duplicateArgs) (any, error) {
		e.Select(in.IDs...)
		return e.Duplicate(in.DX, in.DY), nil
	})
	add(t, "group", "Groups layers that share a parent (or wraps them in a frame).", func(e *editor.Editor, in groupArgs) (any, error) {
		e.Select(in.IDs...)
		g, err := e.Group(in.AsFrame)
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": g.ID}, nil
	})
	add(t, "boolean", "Combines layers' outlines into one vector layer that replaces them.", func(e *editor.Editor, in booleanArgs) (any, error) {
		op, ok := editor.BooleanOps[in.Op]
		if !ok {
			return nil, fmt.Errorf("op %q: use union, subtract, intersect or exclude", in.Op)
		}
		e.Select(in.IDs...)
		v, err := e.Boolean(op)
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": v.ID}, nil
	})
	add(t, "flatten", "Turns shapes (rectangles, ellipses, polygons, stars, lines) into editable vector layers.", func(e *editor.Editor, in idsArgs) (any, error) {
		e.Flatten(in.IDs...)
		return in.IDs, nil
	})
	add(t, "ungroup", "Replaces groups or frames by their children.", func(e *editor.Editor, in idsArgs) (any, error) {
		e.Select(in.IDs...)
		e.Ungroup()
		return e.Selection(), nil
	})
	add(t, "align", "Aligns or distributes layers (a single layer aligns within its parent).", func(e *editor.Editor, in alignArgs) (any, error) {
		a, ok := alignments[in.Align]
		if !ok {
			return nil, fmt.Errorf("unknown alignment %q", in.Align)
		}
		e.Select(in.IDs...)
		e.Align(a)
		return "aligned", nil
	})
	add(t, "reorder", "Changes stacking order among siblings.", func(e *editor.Editor, in reorderArgs) (any, error) {
		z, ok := orders[in.Order]
		if !ok {
			return nil, fmt.Errorf("unknown order %q", in.Order)
		}
		e.Select(in.IDs...)
		e.Reorder(z)
		return "reordered", nil
	})
}
