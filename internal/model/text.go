package model

// TextAlign is horizontal text alignment.
type TextAlign string

// Horizontal alignments.
const (
	TextLeft    TextAlign = "LEFT"
	TextCenter  TextAlign = "CENTER"
	TextRight   TextAlign = "RIGHT"
	TextJustify TextAlign = "JUSTIFIED"
)

// TextVAlign is vertical text alignment inside the text box.
type TextVAlign string

// Vertical alignments.
const (
	TextTop    TextVAlign = "TOP"
	TextMiddle TextVAlign = "CENTER"
	TextBottom TextVAlign = "BOTTOM"
)

// TextAutoResize says how a text box sizes itself.
type TextAutoResize string

// Text sizing modes.
const (
	TextAutoWidth  TextAutoResize = "WIDTH_AND_HEIGHT"
	TextAutoHeight TextAutoResize = "HEIGHT"
	TextFixed      TextAutoResize = "NONE"
)

// TextDecoration underlines or strikes text.
type TextDecoration string

// Decorations.
const (
	DecorationNone      TextDecoration = "NONE"
	DecorationUnderline TextDecoration = "UNDERLINE"
	DecorationStrike    TextDecoration = "STRIKETHROUGH"
)

// TextCase transforms letters.
type TextCase string

// Letter cases.
const (
	CaseOriginal TextCase = "ORIGINAL"
	CaseUpper    TextCase = "UPPER"
	CaseLower    TextCase = "LOWER"
	CaseTitle    TextCase = "TITLE"
)

// TextStyle is the typography of a text layer.
type TextStyle struct {
	FontFamily    string         `json:"fontFamily,omitempty"`
	FontSize      float64        `json:"fontSize,omitempty"`
	FontWeight    int            `json:"fontWeight,omitempty"` // 100-900
	Italic        bool           `json:"italic,omitempty"`
	LineHeight    float64        `json:"lineHeight,omitempty"` // px; 0 is auto
	LetterSpacing float64        `json:"letterSpacing,omitempty"`
	Align         TextAlign      `json:"align,omitempty"`
	VAlign        TextVAlign     `json:"vAlign,omitempty"`
	Decoration    TextDecoration `json:"decoration,omitempty"`
	Case          TextCase       `json:"case,omitempty"`
}

// Text is the content of a text layer.
type Text struct {
	Characters string         `json:"characters"`
	Style      TextStyle      `json:"style"`
	AutoResize TextAutoResize `json:"autoResize,omitempty"`
	StyleID    string         `json:"styleId,omitempty"`
}

// DefaultTextStyle is the style new text layers start with.
func DefaultTextStyle() TextStyle {
	return TextStyle{FontFamily: "Inter", FontSize: 16, FontWeight: 400, Align: TextLeft, VAlign: TextTop}
}

// EffectiveSize returns the font size, 16 when unset.
func (s TextStyle) EffectiveSize() float64 {
	if s.FontSize <= 0 {
		return 16
	}
	return s.FontSize
}

// EffectiveWeight returns the weight, 400 when unset.
func (s TextStyle) EffectiveWeight() int {
	if s.FontWeight == 0 {
		return 400
	}
	return s.FontWeight
}

// EffectiveLineHeight returns the line height in px, 1.25 × size when auto.
func (s TextStyle) EffectiveLineHeight() float64 {
	if s.LineHeight > 0 {
		return s.LineHeight
	}
	return s.EffectiveSize() * 1.25
}
