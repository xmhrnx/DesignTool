package css

import (
	"fmt"
	"sort"
	"strings"
)

// Sheet is a list of rules from one or more <style> elements.
type Sheet struct {
	Rules []Rule
}

// Parse reads a style sheet into s, appending its rules after the ones
// already there. It returns warnings for what it skipped.
func (s *Sheet) Parse(src string) []string {
	var warnings []string
	src = stripComments(src)
	for {
		open := strings.IndexByte(src, '{')
		if open < 0 {
			return warnings
		}
		head := strings.TrimSpace(src[:open])
		end := matchingBrace(src, open)
		body := src[open+1 : end]
		if end < len(src) {
			src = src[end+1:]
		} else {
			src = ""
		}
		if strings.HasPrefix(head, "@") {
			warnings = append(warnings, fmt.Sprintf("css: %s rules are not supported", strings.Fields(head)[0]))
			continue
		}
		decls := ParseDeclarations(body)
		for _, part := range strings.Split(head, ",") {
			sel, ok := ParseSelector(part)
			if !ok {
				warnings = append(warnings, fmt.Sprintf("css: selector %q is not supported", strings.TrimSpace(part)))
				continue
			}
			s.Rules = append(s.Rules, Rule{Selector: sel, Decls: decls, Order: len(s.Rules)})
		}
	}
}

// matchingBrace returns the index of the brace closing the one at open,
// or len(s) when it is unbalanced.
func matchingBrace(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(s)
}

// Match returns the declarations that apply to an element, lowest
// precedence first (by specificity, then by order in the sheet), split
// into normal and !important ones.
func (s *Sheet) Match(tag, id string, classes []string) (normal, important []Decl) {
	var hits []Rule
	for _, r := range s.Rules {
		if r.Selector.Matches(tag, id, classes) {
			hits = append(hits, r)
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		si, sj := hits[i].Selector.Specificity(), hits[j].Selector.Specificity()
		if si != sj {
			return si < sj
		}
		return hits[i].Order < hits[j].Order
	})
	for _, r := range hits {
		for _, d := range r.Decls {
			if d.Important {
				important = append(important, d)
			} else {
				normal = append(normal, d)
			}
		}
	}
	return normal, important
}
