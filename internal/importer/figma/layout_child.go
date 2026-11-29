package figma

import (
	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// sizings maps layoutSizing values.
var sizings = map[string]model.Sizing{
	"FIXED": model.SizingFixed, "HUG": model.SizingHug, "FILL": model.SizingFill,
}

// constraintsH and constraintsV map resizing constraints.
var (
	constraintsH = map[string]model.Constraint{
		"LEFT": model.ConstraintStart, "RIGHT": model.ConstraintEnd, "LEFT_RIGHT": model.ConstraintBoth,
		"CENTER": model.ConstraintCenter, "SCALE": model.ConstraintScale,
	}
	constraintsV = map[string]model.Constraint{
		"TOP": model.ConstraintStart, "BOTTOM": model.ConstraintEnd, "TOP_BOTTOM": model.ConstraintBoth,
		"CENTER": model.ConstraintCenter, "SCALE": model.ConstraintScale,
	}
)

// layoutChild copies how n sits in its parent: constraints, and sizing
// and positioning inside an auto layout parent.
func (c *converter) layoutChild(n *model.Node, f, parent *wire.Node) {
	if k := f.Constraints; k != nil {
		n.Constraints = model.Constraints{H: constraintsH[k.Horizontal], V: constraintsV[k.Vertical]}
	}
	lc := model.LayoutChild{
		SizingH: sizings[f.LayoutSizingHorizontal],
		SizingV: sizings[f.LayoutSizingVertical],
		MinW:    deref(f.MinWidth), MaxW: deref(f.MaxWidth),
		MinH: deref(f.MinHeight), MaxH: deref(f.MaxHeight),
	}
	inAuto := parent != nil && (parent.LayoutMode == "HORIZONTAL" || parent.LayoutMode == "VERTICAL")
	if inAuto {
		lc.Absolute = f.LayoutPositioning == "ABSOLUTE"
		legacySizing(&lc, f, parent.LayoutMode == "HORIZONTAL")
	}
	n.LayoutChild = lc
}

// legacySizing fills sizing from the older layoutGrow / layoutAlign
// fields when layoutSizing* is absent.
func legacySizing(lc *model.LayoutChild, f *wire.Node, horizontal bool) {
	primary, counter := &lc.SizingH, &lc.SizingV
	if !horizontal {
		primary, counter = counter, primary
	}
	if *primary == "" && f.LayoutGrow > 0 {
		*primary = model.SizingFill
	}
	if *counter == "" && f.LayoutAlign == "STRETCH" {
		*counter = model.SizingFill
	}
}

// deref reads an optional number, 0 when absent.
func deref(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}
