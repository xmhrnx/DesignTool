package common

import "designtool/internal/model"

// Typography is the text style and content of a text layer.
type Typography struct {
	Content       string
	Family        string
	Size          float64
	SizeVar       string
	Weight        int
	Italic        bool
	LineHeight    float64 // px; 0 is normal
	LetterSpacing float64
	Align         model.TextAlign
	VAlign        model.TextVAlign
	Decoration    model.TextDecoration
	Case          model.TextCase
	Color         model.Color
	ColorVar      string
	// Gradient is set for gradient-filled text; Color is its first stop.
	Gradient *Background
}
