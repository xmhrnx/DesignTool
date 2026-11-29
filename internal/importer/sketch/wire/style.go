package wire

// Winding rules.
const (
	WindingNonZero = 0
	WindingEvenOdd = 1
)

// Style is the appearance of a layer or of a shared style.
type Style struct {
	Fills           []Fill           `json:"fills"`
	Borders         []Border         `json:"borders"`
	BorderOptions   *BorderOptions   `json:"borderOptions"`
	Shadows         []Shadow         `json:"shadows"`
	InnerShadows    []Shadow         `json:"innerShadows"`
	Blur            *Blur            `json:"blur"`
	ContextSettings *ContextSettings `json:"contextSettings"`
	TextStyle       *TextStyle       `json:"textStyle"`
	WindingRule     int              `json:"windingRule"`
}
