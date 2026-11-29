package common

import "designtool/internal/model"

// Size is a layer's size along one axis.
type Size struct {
	// Mode is FIXED (Value applies), HUG (content size) or FILL
	// (stretch in the parent).
	Mode model.Sizing
	// Value is the size in px for FIXED, and the designed size otherwise.
	Value float64
	// Var is the ID of a variable bound to the size, if any.
	Var string
}

// Fixed reports whether the size is a fixed length.
func (s Size) Fixed() bool { return s.Mode == model.SizingFixed }
