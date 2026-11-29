package wire

// Text transforms.
const (
	TransformNone  = 0
	TransformUpper = 1
	TransformLower = 2
)

// Vertical alignments (textStyleVerticalAlignmentKey).
const (
	VAlignTop    = 0
	VAlignMiddle = 1
	VAlignBottom = 2
)

// TextAttributes are the attributes of a text run, or of a text style.
type TextAttributes struct {
	Font              *FontDescriptor `json:"MSAttributedStringFontAttribute"`
	Color             *Color          `json:"MSAttributedStringColorAttribute"`
	TextTransform     int             `json:"MSAttributedStringTextTransformAttribute"`
	Kerning           *float64        `json:"kerning"`
	ParagraphStyle    *ParagraphStyle `json:"paragraphStyle"`
	Underline         int             `json:"underlineStyle"`
	Strikethrough     int             `json:"strikethroughStyle"`
	VerticalAlignment int             `json:"textStyleVerticalAlignmentKey"`
}
