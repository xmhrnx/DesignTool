package scan

// Cap is the shape drawn at the ends of open stroked subpaths.
type Cap uint8

const (
	// ButtCap ends the stroke flush with the endpoint.
	ButtCap Cap = iota
	// RoundCap ends the stroke with a half circle.
	RoundCap
	// SquareCap extends the stroke by half its width.
	SquareCap
)

// Join is the shape drawn where stroked segments meet.
type Join uint8

const (
	// MiterJoin extends the edges to a point, up to the miter limit.
	MiterJoin Join = iota
	// RoundJoin rounds the corner.
	RoundJoin
	// BevelJoin cuts the corner off.
	BevelJoin
)
