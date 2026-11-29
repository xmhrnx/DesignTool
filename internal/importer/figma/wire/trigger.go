package wire

// Trigger starts an interaction.
type Trigger struct {
	Type    string  `json:"type"`    // ON_CLICK, ON_HOVER, ON_PRESS, ON_DRAG, AFTER_TIMEOUT, ...
	Timeout float64 `json:"timeout"` // seconds, AFTER_TIMEOUT
}
