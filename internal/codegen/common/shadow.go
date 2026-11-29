package common

import "designtool/internal/model"

// Shadow is a drop or inner shadow.
type Shadow struct {
	X, Y, Blur, Spread float64
	Color              model.Color
	Inset              bool
}
