// Package units parses the numbers, number lists and lengths used in SVG
// attributes.
package units

import "strconv"

// Numbers reads a list of numbers separated by spaces and/or commas.
// SVG allows omitting separators before a sign or a second decimal
// point ("10-5", "0.5.5"). Parsing stops at the first malformed token.
func Numbers(s string) []float64 {
	var out []float64
	i := 0
	for i < len(s) {
		for i < len(s) && isSep(s[i]) {
			i++
		}
		if i >= len(s) {
			break
		}
		j := scanNumber(s, i)
		if j == i {
			break
		}
		v, err := strconv.ParseFloat(s[i:j], 64)
		if err != nil {
			break
		}
		out = append(out, v)
		i = j
	}
	return out
}

// scanNumber returns the end of the number starting at i (i when none).
func scanNumber(s string, i int) int {
	j := i
	if j < len(s) && (s[j] == '-' || s[j] == '+') {
		j++
	}
	digits, dot := false, false
	for j < len(s) {
		c := s[j]
		switch {
		case c >= '0' && c <= '9':
			digits = true
		case c == '.' && !dot:
			dot = true
		default:
			goto exp
		}
		j++
	}
exp:
	if !digits {
		return i
	}
	if j < len(s) && (s[j] == 'e' || s[j] == 'E') {
		k := j + 1
		if k < len(s) && (s[k] == '-' || s[k] == '+') {
			k++
		}
		if k < len(s) && s[k] >= '0' && s[k] <= '9' {
			for k < len(s) && s[k] >= '0' && s[k] <= '9' {
				k++
			}
			j = k
		}
	}
	return j
}

func isSep(c byte) bool {
	return c == ' ' || c == ',' || c == '\t' || c == '\n' || c == '\r'
}
