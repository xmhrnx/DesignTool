package common

import "designtool/internal/model"

// Flex is the auto layout of a container, flexbox-style.
type Flex struct {
	// Column is true for vertical layout.
	Column bool
	Gap    float64
	GapVar string
	// CounterGap is the gap between wrapped lines.
	CounterGap float64
	// Padding is top, right, bottom, left; PaddingVar binds all four.
	Padding    [4]float64
	PaddingVar string
	Justify    model.LayoutAlign
	Align      model.LayoutAlign
	Wrap       bool
	// Grid lays children in Columns equal columns (and Rows rows, 0 for
	// as many as needed); CounterGap is then the row gap.
	Grid    bool
	Columns int
	Rows    int
}
