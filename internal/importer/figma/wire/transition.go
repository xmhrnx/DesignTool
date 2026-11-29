package wire

// Transition animates a navigation.
type Transition struct {
	Type     string  `json:"type"`     // DISSOLVE, SMART_ANIMATE, MOVE_IN, PUSH, ...
	Duration float64 `json:"duration"` // seconds
}
