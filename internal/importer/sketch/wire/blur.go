package wire

// Blur types.
const (
	BlurGaussian   = 0
	BlurMotion     = 1
	BlurZoom       = 2
	BlurBackground = 3
)

// Blur is the one blur a style may have.
type Blur struct {
	IsEnabled bool    `json:"isEnabled"`
	Radius    float64 `json:"radius"`
	Type      int     `json:"type"`
}
