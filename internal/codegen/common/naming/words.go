package naming

import (
	"strings"
	"unicode"
)

// Words splits s into lower-case ASCII-ish words at spaces, punctuation
// and lower-to-upper case changes: "Card / Title2" -> ["card", "title2"].
func Words(s string) []string {
	var words []string
	var cur []rune
	flush := func() {
		if len(cur) > 0 {
			words = append(words, strings.ToLower(string(cur)))
			cur = cur[:0]
		}
	}
	runes := []rune(s)
	for i, r := range runes {
		switch {
		case !isWordRune(r):
			flush()
		case unicode.IsUpper(r) && i > 0 && unicode.IsLower(runes[i-1]):
			flush()
			cur = append(cur, r)
		default:
			cur = append(cur, r)
		}
	}
	flush()
	return words
}

// isWordRune reports whether r can appear in an identifier: ASCII
// letters and digits only, so the result is valid in every target.
func isWordRune(r rune) bool {
	return r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r))
}
