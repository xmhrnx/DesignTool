package left

import (
	"strings"

	"designtool/internal/model"
)

// Search the current page, including collapsed and hidden descendants.
// Keep the lowercase index only while search is open. A new keystroke
// filters it without rebuilding the strings for every layer.
type layerMatches struct {
	page    *model.Page
	rev     uint64
	index   []searchLayer
	query   string
	kind    model.NodeType
	results []*model.Node
}

type searchLayer struct {
	n          *model.Node
	rev        uint64
	name, text string
}

// update reports whether the results changed.
func (m *layerMatches) update(p *model.Page, query string, kind model.NodeType) bool {
	if m.page == p && m.rev == p.Rev() && m.query == query && m.kind == kind {
		return false
	}
	if m.page != p || m.rev != p.Rev() {
		if m.page != p {
			*m = layerMatches{page: p, index: make([]searchLayer, 0, len(p.Children))}
		}
		m.rev = p.Rev()
		count := m.indexLayers(p.Children, 0)
		clear(m.index[count:])
		m.index = m.index[:count]
		if cap(m.results) < count || cap(m.results) > max(64, 2*count) {
			m.results = make([]*model.Node, 0, count)
		} else {
			clear(m.results[:cap(m.results)])
		}
	}
	m.query, m.kind = query, kind
	q := strings.ToLower(strings.TrimSpace(query))
	m.results = m.results[:0]
	for _, entry := range m.index {
		if kind != "" && entry.n.Type != kind {
			continue
		}
		if strings.Contains(entry.name, q) || strings.Contains(entry.text, q) {
			m.results = append(m.results, entry.n)
		}
	}
	return true
}

// Reuse unchanged entries while dragging on the canvas. Rebuilding every
// lowercase name for each mouse move cost 50,002 allocations on a 50k page.
func (m *layerMatches) indexLayers(nodes []*model.Node, pos int) int {
	for i := len(nodes) - 1; i >= 0; i-- {
		n := nodes[i]
		if pos == len(m.index) {
			m.index = append(m.index, searchLayer{})
		}
		entry := &m.index[pos]
		if entry.n != n || entry.rev != n.Rev() {
			*entry = searchLayer{n: n, rev: n.Rev(), name: strings.ToLower(n.Name)}
			if n.Text != nil {
				entry.text = strings.ToLower(n.Text.Characters)
			}
		}
		pos = m.indexLayers(n.Children, pos+1)
	}
	return pos
}

func kindLabel(t model.NodeType) string {
	s := strings.ReplaceAll(strings.ToLower(string(t)), "_", " ")
	if s == "" {
		return "Layer"
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
