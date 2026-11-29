package sketch

import (
	"fmt"
	"sort"

	"designtool/internal/model"
)

// converter holds the state of one import.
type converter struct {
	doc          *model.Document
	archive      *archive
	masters      map[string]*master       // symbolID -> master
	pending      map[*model.Node]*pending // instances to expand
	instances    []*model.Node            // instances in document order
	fillStyles   map[string]string        // shared style ID -> fill style ID
	effectStyles map[string]string        // shared style ID -> effect style ID
	textStyles   map[string]string        // shared text style ID -> text style ID
	emptyStyles  map[string]bool          // shared styles with nothing to import
	images       map[string]string        // archive path -> image hash
	warnings     []string
	warned       map[string]bool
	counts       map[string]int // repeated issues, reported once with a count
}

// newConverter starts an import of a into an empty document.
func newConverter(a *archive) *converter {
	return &converter{
		doc:          &model.Document{Schema: model.SchemaVersion, Name: "Sketch import", NextID: 1},
		archive:      a,
		masters:      map[string]*master{},
		pending:      map[*model.Node]*pending{},
		fillStyles:   map[string]string{},
		effectStyles: map[string]string{},
		textStyles:   map[string]string{},
		emptyStyles:  map[string]bool{},
		images:       map[string]string{},
		warned:       map[string]bool{},
		counts:       map[string]int{},
	}
}

// warnf records a warning once.
func (c *converter) warnf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if c.warned[msg] {
		return
	}
	c.warned[msg] = true
	c.warnings = append(c.warnings, msg)
}

// count records one occurrence of a repeated issue; what is a message
// with a %d for the total.
func (c *converter) count(what string) { c.counts[what]++ }

// flushCounts turns the counted issues into warnings, sorted for a
// stable order.
func (c *converter) flushCounts() {
	keys := make([]string, 0, len(c.counts))
	for k := range c.counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		c.warnf(k, c.counts[k])
	}
}
