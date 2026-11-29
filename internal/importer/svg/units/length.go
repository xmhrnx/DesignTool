package units

import (
	"strconv"
	"strings"
)

// pxPerUnit converts absolute CSS units to pixels.
var pxPerUnit = map[string]float64{
	"": 1, "px": 1, "pt": 4.0 / 3, "pc": 16, "mm": 96 / 25.4, "cm": 96 / 2.54,
	"in": 96, "em": 16, "rem": 16, "ex": 8,
}

// Length parses a CSS/SVG length into pixels. Percentages are taken of
// ref. ok is false for an empty or malformed value.
func Length(s string, ref float64) (v float64, ok bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	if strings.HasSuffix(s, "%") {
		f, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, "%")), 64)
		if err != nil {
			return 0, false
		}
		return f / 100 * ref, true
	}
	end := scanNumber(s, 0)
	if end == 0 {
		return 0, false
	}
	f, err := strconv.ParseFloat(s[:end], 64)
	if err != nil {
		return 0, false
	}
	k, known := pxPerUnit[strings.ToLower(strings.TrimSpace(s[end:]))]
	if !known {
		return 0, false
	}
	return f * k, true
}

// LengthOr parses s like Length and returns def when it is missing or
// malformed.
func LengthOr(s string, ref, def float64) float64 {
	if v, ok := Length(s, ref); ok {
		return v
	}
	return def
}

// Fraction parses a number or a percentage as a fraction ("50%" and
// "0.5" are both 0.5), returning def when malformed.
func Fraction(s string, def float64) float64 {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "%") {
		if f, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64); err == nil {
			return f / 100
		}
		return def
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return def
}
