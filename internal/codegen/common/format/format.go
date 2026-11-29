// Package format writes numbers for generated code: short decimals with
// trailing zeros trimmed, CSS pixel lengths and rounded dp integers.
package format

import (
	"math"
	"strconv"
)

// Num formats f with at most three decimals and no trailing zeros:
// 1.5, 12, -0.333. Negative zero prints as 0.
func Num(f float64) string {
	r := math.Round(f*1000) / 1000
	if r == 0 {
		return "0"
	}
	return strconv.FormatFloat(r, 'f', -1, 64)
}

// Px formats a CSS length: "12px", or "0" for zero.
func Px(f float64) string {
	s := Num(f)
	if s == "0" {
		return s
	}
	return s + "px"
}

// Int rounds f to the nearest integer, halves away from zero.
func Int(f float64) int { return int(math.Round(f)) }
