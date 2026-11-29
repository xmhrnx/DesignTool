package wire

// Gradient types.
const (
	GradientLinear  = 0
	GradientRadial  = 1
	GradientAngular = 2
)

// Gradient is a linear, radial or angular gradient. From and To are
// "{x, y}" points in the layer's box, normalized to 0-1.
type Gradient struct {
	GradientType int            `json:"gradientType"`
	From         string         `json:"from"`
	To           string         `json:"to"`
	Stops        []GradientStop `json:"stops"`
}
