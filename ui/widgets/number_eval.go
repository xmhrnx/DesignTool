package widgets

import (
	"math"
	"strconv"
	"strings"
)

// evalNumber reads a number or "a op b" (op one of + - * /). A leading
// operator applies to cur: "+8" adds eight, "*2" doubles.
func evalNumber(s string, cur float64) (float64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(strings.TrimSuffix(s, "%"), ",", "."))
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		return v, true
	}
	if s == "" {
		return 0, false
	}
	if strings.ContainsRune("+*/", rune(s[0])) {
		s = strconv.FormatFloat(cur, 'f', -1, 64) + s
	}
	for i := len(s) - 1; i > 0; i-- {
		op := s[i]
		if !strings.ContainsRune("+-*/", rune(op)) {
			continue
		}
		a, okA := evalNumber(s[:i], cur)
		b, err := strconv.ParseFloat(strings.TrimSpace(s[i+1:]), 64)
		if !okA || err != nil {
			continue
		}
		switch op {
		case '+':
			return a + b, true
		case '-':
			return a - b, true
		case '*':
			return a * b, true
		case '/':
			if b == 0 {
				return 0, false
			}
			return a / b, true
		}
	}
	return 0, false
}

// formatNumber trims trailing zeros.
func formatNumber(v float64, decimals int) string {
	p := math.Pow(10, float64(decimals))
	v = math.Round(v*p) / p
	return strconv.FormatFloat(v, 'f', -1, 64)
}
