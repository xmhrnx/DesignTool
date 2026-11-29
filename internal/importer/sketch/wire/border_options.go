package wire

// Line caps and joins.
const (
	CapButt   = 0
	CapRound  = 1
	CapSquare = 2
	JoinMiter = 0
	JoinRound = 1
	JoinBevel = 2
)

// BorderOptions holds the stroke geometry shared by all borders.
type BorderOptions struct {
	IsEnabled     bool      `json:"isEnabled"`
	DashPattern   []float64 `json:"dashPattern"`
	LineCapStyle  int       `json:"lineCapStyle"`
	LineJoinStyle int       `json:"lineJoinStyle"`
}
