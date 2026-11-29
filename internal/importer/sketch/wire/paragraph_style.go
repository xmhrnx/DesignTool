package wire

// Paragraph alignments (NSTextAlignment).
const (
	AlignLeft      = 0
	AlignRight     = 1
	AlignCenter    = 2
	AlignJustified = 3
	AlignNatural   = 4
)

// ParagraphStyle holds alignment and line height of a text run.
type ParagraphStyle struct {
	Alignment         *int    `json:"alignment"`
	MaximumLineHeight float64 `json:"maximumLineHeight"`
	MinimumLineHeight float64 `json:"minimumLineHeight"`
}
