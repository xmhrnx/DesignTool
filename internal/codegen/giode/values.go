package giode

import (
	"strconv"

	"designtool/internal/codegen/common/format"
	"designtool/internal/model"
)

// dp writes a length rounded to whole dp.
func dp(f float64) string { return strconv.Itoa(format.Int(f)) }

// offset writes an absolute offset; 0 is giode.Flush, since a zero
// offset means unset.
func offset(f float64) string {
	if format.Int(f) == 0 {
		return "giode.Flush"
	}
	return dp(f)
}

// color writes a color as a quoted CSS color string.
func color(c model.Color) string { return strconv.Quote(c.CSS()) }
