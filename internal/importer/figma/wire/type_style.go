package wire

// TypeStyle is the typography of a text node.
type TypeStyle struct {
	FontFamily          string  `json:"fontFamily"`
	FontWeight          float64 `json:"fontWeight"`
	FontSize            float64 `json:"fontSize"`
	Italic              bool    `json:"italic"`
	LineHeightPx        float64 `json:"lineHeightPx"`
	LineHeightUnit      string  `json:"lineHeightUnit"`
	LetterSpacing       float64 `json:"letterSpacing"`
	TextAlignHorizontal string  `json:"textAlignHorizontal"`
	TextAlignVertical   string  `json:"textAlignVertical"`
	TextCase            string  `json:"textCase"`
	TextDecoration      string  `json:"textDecoration"`
	TextAutoResize      string  `json:"textAutoResize"`
}
