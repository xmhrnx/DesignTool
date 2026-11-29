package css

import "strings"

// Selector is one compound selector: an optional element name ("*" or
// empty matches any), an optional id and any number of classes.
type Selector struct {
	Tag     string
	ID      string
	Classes []string
}

// ParseSelector reads a compound selector such as "rect.big" or "#logo".
// ok is false for combinators, pseudo-classes and attribute selectors,
// which are not supported.
func ParseSelector(s string) (sel Selector, ok bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, " \t\n>+~[:") {
		return Selector{}, false
	}
	i := 0
	for i < len(s) && s[i] != '.' && s[i] != '#' {
		i++
	}
	sel.Tag = s[:i]
	for i < len(s) {
		kind := s[i]
		j := i + 1
		for j < len(s) && s[j] != '.' && s[j] != '#' {
			j++
		}
		name := s[i+1 : j]
		if name == "" {
			return Selector{}, false
		}
		if kind == '#' {
			sel.ID = name
		} else {
			sel.Classes = append(sel.Classes, name)
		}
		i = j
	}
	return sel, true
}

// Specificity orders selectors: ids beat classes beat element names.
func (s Selector) Specificity() int {
	n := len(s.Classes) * 10
	if s.ID != "" {
		n += 100
	}
	if s.Tag != "" && s.Tag != "*" {
		n++
	}
	return n
}

// Matches reports whether an element with this tag, id and classes is
// selected.
func (s Selector) Matches(tag, id string, classes []string) bool {
	if s.Tag != "" && s.Tag != "*" && s.Tag != tag {
		return false
	}
	if s.ID != "" && s.ID != id {
		return false
	}
	for _, want := range s.Classes {
		found := false
		for _, c := range classes {
			found = found || c == want
		}
		if !found {
			return false
		}
	}
	return true
}
