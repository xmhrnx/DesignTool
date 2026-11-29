package writer

import (
	"bytes"
	"sort"
)

// Dict is a PDF dictionary keyed by name (without the slash). Keys are
// written in sorted order, with Type and Subtype first, so output is
// deterministic.
type Dict map[string]Object

// WritePDF writes the dictionary in << >> delimiters.
func (d Dict) WritePDF(b *bytes.Buffer) {
	b.WriteString("<<")
	for _, k := range d.keys() {
		b.WriteByte(' ')
		Name(k).WritePDF(b)
		b.WriteByte(' ')
		writeObject(b, d[k])
	}
	b.WriteString(" >>")
}

// keys returns the dictionary keys in output order.
func (d Dict) keys() []string {
	keys := make([]string, 0, len(d))
	for k := range d {
		keys = append(keys, k)
	}
	rank := func(k string) int {
		switch k {
		case "Type":
			return 0
		case "Subtype":
			return 1
		}
		return 2
	}
	sort.Slice(keys, func(i, j int) bool {
		ri, rj := rank(keys[i]), rank(keys[j])
		if ri != rj {
			return ri < rj
		}
		return keys[i] < keys[j]
	})
	return keys
}
