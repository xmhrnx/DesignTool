package giode

import "designtool/internal/model"

// fontWeights maps CSS weights to Giode constants.
var fontWeights = map[int]string{
	100: "giode.FontWeightThin", 200: "giode.FontWeightExtraLight", 300: "giode.FontWeightLight",
	400: "giode.FontWeightNormal", 500: "giode.FontWeightMedium", 600: "giode.FontWeightSemiBold",
	700: "giode.FontWeightBold", 800: "giode.FontWeightExtraBold", 900: "giode.FontWeightBlack",
}

// justify maps a primary-axis alignment.
func justify(a model.LayoutAlign) string {
	switch a {
	case model.AlignCenter:
		return "giode.JustifyCenter"
	case model.AlignEnd:
		return "giode.JustifyEnd"
	case model.AlignSpaceBetween:
		return "giode.JustifySpaceBetween"
	}
	return "giode.JustifyStart"
}

// align maps a counter-axis alignment.
func align(a model.LayoutAlign) string {
	switch a {
	case model.AlignCenter:
		return "giode.AlignCenter"
	case model.AlignEnd:
		return "giode.AlignEnd"
	case model.AlignStretch:
		return "giode.AlignStretch"
	case model.AlignBaseline:
		return "giode.AlignBaseline"
	}
	return "giode.AlignStart"
}

// fontWeight maps a weight, rounded to the nearest hundred.
func fontWeight(w int) string {
	w = min(900, max(100, (w+50)/100*100))
	return fontWeights[w]
}

// textAlign maps a horizontal text alignment, "" for the default.
func textAlign(a model.TextAlign) string {
	switch a {
	case model.TextCenter:
		return "giode.TextAlignCenter"
	case model.TextRight:
		return "giode.TextAlignEnd"
	}
	return ""
}

// decoration maps a text decoration, "" for none.
func decoration(d model.TextDecoration) string {
	switch d {
	case model.DecorationUnderline:
		return "giode.TextDecorationUnderline"
	case model.DecorationStrike:
		return "giode.TextDecorationLineThrough"
	}
	return ""
}

// textCase maps a letter case, "" for the original.
func textCase(c model.TextCase) string {
	switch c {
	case model.CaseUpper:
		return "giode.TextTransformUppercase"
	case model.CaseLower:
		return "giode.TextTransformLowercase"
	case model.CaseTitle:
		return "giode.TextTransformCapitalize"
	}
	return ""
}
