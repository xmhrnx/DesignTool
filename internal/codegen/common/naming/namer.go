package naming

import "strconv"

// Namer hands out names that are unique within one generated output by
// appending a counter to repeats: "card", "card-2", "card-3".
type Namer struct {
	used map[string]bool
	sep  string
}

// NewNamer returns a Namer whose repeats are suffixed with sep and a
// number ("-" for CSS, "" for identifiers).
func NewNamer(sep string) *Namer {
	return &Namer{used: map[string]bool{}, sep: sep}
}

// Reserve marks name as taken without returning a variant of it.
func (n *Namer) Reserve(name string) { n.used[name] = true }

// Unique returns base, or base with the lowest free suffix, and marks it
// as taken.
func (n *Namer) Unique(base string) string {
	name := base
	for i := 2; n.used[name]; i++ {
		name = base + n.sep + strconv.Itoa(i)
	}
	n.used[name] = true
	return name
}
