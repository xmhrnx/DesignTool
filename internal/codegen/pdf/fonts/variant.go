package fonts

import (
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomediumitalic"
	"golang.org/x/image/font/gofont/goregular"
)

// Variant identifies one of the embedded Go faces.
type Variant int

// The embedded faces, in the order internal/raster/text numbers them.
const (
	Regular Variant = iota
	Medium
	Bold
	Italic
	MediumItalic
	BoldItalic
)

// VariantFor picks the face for a CSS weight (0 meaning 400) and slant
// the way internal/raster/text.FontFor does: 600 and above is bold, 500
// medium, the rest regular.
func VariantFor(weight int, italic bool) Variant {
	if weight == 0 {
		weight = 400
	}
	v := Regular
	switch {
	case weight >= 600:
		v = Bold
	case weight >= 500:
		v = Medium
	}
	if italic {
		v += Italic
	}
	return v
}

// IsItalic reports whether the face is slanted.
func (v Variant) IsItalic() bool { return v >= Italic }

// IsBold reports whether the face is bold.
func (v Variant) IsBold() bool { return v == Bold || v == BoldItalic }

// TTF returns the face's TrueType program.
func (v Variant) TTF() []byte {
	switch v {
	case Medium:
		return gomedium.TTF
	case Bold:
		return gobold.TTF
	case Italic:
		return goitalic.TTF
	case MediumItalic:
		return gomediumitalic.TTF
	case BoldItalic:
		return gobolditalic.TTF
	}
	return goregular.TTF
}
