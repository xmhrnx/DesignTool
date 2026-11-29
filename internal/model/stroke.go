package model

// StrokeAlign says where a stroke sits relative to the layer's edge.
type StrokeAlign string

// Stroke alignments.
const (
	StrokeInside  StrokeAlign = "INSIDE"
	StrokeCenter  StrokeAlign = "CENTER"
	StrokeOutside StrokeAlign = "OUTSIDE"
)

// StrokeCap is the shape of open path ends.
type StrokeCap string

// Stroke caps.
const (
	CapNone   StrokeCap = "NONE"
	CapRound  StrokeCap = "ROUND"
	CapSquare StrokeCap = "SQUARE"
	CapArrow  StrokeCap = "ARROW"
)

// StrokeJoin is the shape of path corners.
type StrokeJoin string

// Stroke joins.
const (
	JoinMiter StrokeJoin = "MITER"
	JoinRound StrokeJoin = "ROUND"
	JoinBevel StrokeJoin = "BEVEL"
)

// Stroke holds the geometry shared by all of a layer's stroke paints.
type Stroke struct {
	Weight float64     `json:"weight,omitempty"`
	Align  StrokeAlign `json:"align,omitempty"`
	Dashes []float64   `json:"dashes,omitempty"`
	Cap    StrokeCap   `json:"cap,omitempty"`
	Join   StrokeJoin  `json:"join,omitempty"`
}
