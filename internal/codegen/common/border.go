package common

import "designtool/internal/model"

// Border is a layer's stroke as a box border.
type Border struct {
	Width    float64
	WidthVar string
	Color    model.Color
	ColorVar string
	// Gradient is set when the stroke paint is a gradient; Color then
	// holds its first stop.
	Gradient *Background
	Align    model.StrokeAlign
	Dashes   []float64
	Cap      model.StrokeCap
	Join     model.StrokeJoin
}
