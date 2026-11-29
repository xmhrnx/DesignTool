package wire

// Border positions.
const (
	BorderCenter  = 0
	BorderInside  = 1
	BorderOutside = 2
)

// Border is one stroke of a style: a paint plus its thickness and
// position relative to the layer's edge.
type Border struct {
	Fill
	Position  int     `json:"position"`
	Thickness float64 `json:"thickness"`
}
