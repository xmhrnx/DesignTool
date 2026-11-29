package wire

// Constraints says how a node follows its parent when it resizes.
type Constraints struct {
	Vertical   string `json:"vertical"`   // TOP, BOTTOM, CENTER, TOP_BOTTOM, SCALE
	Horizontal string `json:"horizontal"` // LEFT, RIGHT, CENTER, LEFT_RIGHT, SCALE
}
