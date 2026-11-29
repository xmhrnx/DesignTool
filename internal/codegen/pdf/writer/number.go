package writer

import (
	"bytes"
	"math"
	"strconv"
)

// Int is a PDF integer.
type Int int64

// Real is a PDF real number, written in fixed notation.
type Real float64

// Bool is a PDF boolean.
type Bool bool

// WritePDF writes the integer.
func (i Int) WritePDF(b *bytes.Buffer) { b.WriteString(strconv.FormatInt(int64(i), 10)) }

// WritePDF writes the real number with at most four decimals.
func (r Real) WritePDF(b *bytes.Buffer) { b.WriteString(FormatReal(float64(r))) }

// WritePDF writes true or false.
func (v Bool) WritePDF(b *bytes.Buffer) {
	if v {
		b.WriteString("true")
		return
	}
	b.WriteString("false")
}

// FormatReal formats v in PDF real syntax: fixed notation, at most four
// decimals, no exponent and no negative zero. NaN and infinities become 0.
func FormatReal(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	v = math.Round(v*1e4) / 1e4
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}
