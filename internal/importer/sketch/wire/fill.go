package wire

// Fill types.
const (
	FillColor    = 0
	FillGradient = 1
	FillPattern  = 4
	FillNoise    = 5
)

// Pattern fill modes.
const (
	PatternTile    = 0
	PatternFill    = 1
	PatternStretch = 2
	PatternFit     = 3
)

// Fill is one fill of a style. Borders share its paint fields.
type Fill struct {
	IsEnabled       bool             `json:"isEnabled"`
	FillType        int              `json:"fillType"`
	Color           *Color           `json:"color"`
	Gradient        *Gradient        `json:"gradient"`
	ContextSettings *ContextSettings `json:"contextSettings"`
	Image           *FileRef         `json:"image"`
	PatternFillType int              `json:"patternFillType"`
}
