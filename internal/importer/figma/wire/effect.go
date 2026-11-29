package wire

import "designtool/internal/model"

// Effect is a shadow or a blur.
type Effect struct {
	Type    string       `json:"type"`
	Visible *bool        `json:"visible"`
	Radius  float64      `json:"radius"`
	Color   *model.Color `json:"color"`
	Offset  *Vector      `json:"offset"`
	Spread  float64      `json:"spread"`
}
