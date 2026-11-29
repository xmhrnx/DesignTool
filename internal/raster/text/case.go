package text

import (
	"strings"
	"unicode"

	"designtool/internal/model"
)

// ApplyCase transforms s by a text case setting.
func ApplyCase(s string, c model.TextCase) string {
	switch c {
	case model.CaseUpper:
		return strings.ToUpper(s)
	case model.CaseLower:
		return strings.ToLower(s)
	case model.CaseTitle:
		var b strings.Builder
		b.Grow(len(s))
		start := true
		for _, r := range s {
			if start && unicode.IsLetter(r) {
				r = unicode.ToTitle(r)
			}
			start = unicode.IsSpace(r)
			b.WriteRune(r)
		}
		return b.String()
	}
	return s
}
