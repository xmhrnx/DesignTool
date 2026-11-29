package sketch

import "designtool/internal/importer/sketch/wire"

// expandState tracks the expansion of one instance.
type expandState int

// Expansion states; expanding detects symbols that contain themselves.
const (
	stateWaiting expandState = iota
	stateExpanding
	stateDone
)

// pending is a symbol instance whose children and overrides are filled
// in once every symbol master has been read.
type pending struct {
	symbolID  string
	overrides []wire.OverrideValue
	state     expandState
}
