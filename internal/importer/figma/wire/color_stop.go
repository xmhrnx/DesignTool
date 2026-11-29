package wire

import "designtool/internal/model"

// ColorStop is one gradient stop.
type ColorStop struct {
	Position float64     `json:"position"`
	Color    model.Color `json:"color"`
}
