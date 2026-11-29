package font

import "strings"

// Parse splits a PostScript name at its last hyphen into family and
// style ("Inter-Bold" is Inter 700). Names without a style part are
// regular; italic and oblique suffixes set Italic.
func Parse(name string) Info {
	family, style, ok := cutLast(name, "-")
	if !ok {
		family, style = name, ""
	}
	info := Info{Family: family, Weight: 400}
	s := strings.ToLower(style)
	for _, it := range []string{"italic", "oblique"} {
		if strings.HasSuffix(s, it) {
			info.Italic = true
			s = strings.TrimSuffix(s, it)
		}
	}
	if !info.Italic && strings.HasSuffix(s, "it") {
		info.Italic = true
		s = strings.TrimSuffix(s, "it")
	}
	for _, w := range weights {
		if strings.HasSuffix(s, w.suffix) || strings.HasPrefix(s, w.suffix) {
			info.Weight = w.value
			break
		}
	}
	return info
}

// cutLast splits s around the last sep.
func cutLast(s, sep string) (before, after string, ok bool) {
	i := strings.LastIndex(s, sep)
	if i < 0 {
		return s, "", false
	}
	return s[:i], s[i+len(sep):], true
}
