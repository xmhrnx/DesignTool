package wire

import "designtool/internal/model"

// LayoutGrid is a column, row or square grid on a frame.
type LayoutGrid struct {
	Pattern     string       `json:"pattern"` // COLUMNS, ROWS, GRID
	SectionSize float64      `json:"sectionSize"`
	Visible     *bool        `json:"visible"`
	Color       *model.Color `json:"color"`
	GutterSize  float64      `json:"gutterSize"`
	Offset      float64      `json:"offset"`
	Count       int          `json:"count"`
}
