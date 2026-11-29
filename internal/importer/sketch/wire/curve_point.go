package wire

// Curve modes.
const (
	CurveStraight     = 1
	CurveMirrored     = 2
	CurveAsymmetric   = 3
	CurveDisconnected = 4
)

// CurvePoint is one point of a shape's outline. Point, CurveFrom and
// CurveTo are "{x, y}" strings normalized to the layer's box; CurveTo
// is the control point of the segment arriving at the point, CurveFrom
// of the segment leaving it.
type CurvePoint struct {
	CornerRadius float64 `json:"cornerRadius"`
	CurveFrom    string  `json:"curveFrom"`
	CurveTo      string  `json:"curveTo"`
	Point        string  `json:"point"`
	CurveMode    int     `json:"curveMode"`
	HasCurveFrom bool    `json:"hasCurveFrom"`
	HasCurveTo   bool    `json:"hasCurveTo"`
}
