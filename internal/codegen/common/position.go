package common

// PositionMode says how a layer is placed in its parent.
type PositionMode int

// Position modes.
const (
	// PosRoot is a top-level exported layer: placed by the page, not by
	// a parent.
	PosRoot PositionMode = iota
	// PosFlow is a child laid out by an auto layout (flex) parent.
	PosFlow
	// PosAbsolute is placed at X, Y relative to the parent's box.
	PosAbsolute
)
