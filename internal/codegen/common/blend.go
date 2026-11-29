package common

import (
	"strings"

	"designtool/internal/model"
)

// blendCSS returns the CSS mix-blend-mode for m, "" for normal.
func blendCSS(m model.BlendMode) string {
	if m == "" || m == model.BlendNormal {
		return ""
	}
	return strings.ToLower(string(m))
}
