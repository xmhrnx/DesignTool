package naming

import "strings"

// fallbackWord is used when a name has no usable characters.
const fallbackWord = "layer"

// PascalCase joins the words of s as "CardTitle". The result starts with
// a letter and is never a reserved word.
func PascalCase(s string) string {
	return safe(joinCapitalized(Words(s), true), true)
}

// CamelCase joins the words of s as "cardTitle". The result starts with
// a letter and is never a reserved word.
func CamelCase(s string) string {
	return safe(joinCapitalized(Words(s), false), false)
}

// KebabCase joins the words of s as "card-title", for CSS classes and
// custom properties. The result starts with a letter.
func KebabCase(s string) string {
	w := Words(s)
	if len(w) == 0 {
		return fallbackWord
	}
	out := strings.Join(w, "-")
	if !startsWithLetter(out) {
		out = "x-" + out
	}
	return out
}

func joinCapitalized(words []string, firstUpper bool) string {
	var b strings.Builder
	for i, w := range words {
		if i == 0 && !firstUpper {
			b.WriteString(w)
			continue
		}
		b.WriteString(strings.ToUpper(w[:1]) + w[1:])
	}
	return b.String()
}

// safe makes id a valid identifier that is not reserved.
func safe(id string, upper bool) string {
	if id == "" {
		id = fallbackWord
		if upper {
			id = "Layer"
		}
	}
	if !startsWithLetter(id) {
		if upper {
			id = "N" + id
		} else {
			id = "n" + id
		}
	}
	if IsReserved(id) {
		id += "_"
	}
	return id
}

func startsWithLetter(s string) bool {
	c := s[0]
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
