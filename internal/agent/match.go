package agent

import (
	"strings"

	"designtool/internal/model"
)

func matches(n *model.Node, q string) bool {
	if q == "" {
		return true
	}
	q = strings.ToLower(q)
	if strings.Contains(strings.ToLower(n.Name), q) {
		return true
	}
	return n.Text != nil && strings.Contains(strings.ToLower(n.Text.Characters), q)
}

func parseColor(s string) (model.Color, error) { return model.ParseColor(s) }
