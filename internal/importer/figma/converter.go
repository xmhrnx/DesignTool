package figma

import (
	"fmt"
	"sort"

	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// placeholder prefixes Figma IDs stored in reference fields until relink
// maps them to document IDs.
const placeholder = "figma:"

// converter holds the state of one import.
type converter struct {
	doc        *model.Document
	ids        map[string]string // Figma node ID -> document node ID
	components map[string]wire.ComponentMeta
	styleMeta  map[string]wire.StyleMeta
	styles     map[string]*model.Style // Figma style ID -> imported style
	warnings   []string
	warned     map[string]bool
	counts     map[string]int // repeated issues, reported once with a count
}

// newConverter starts an import into an empty document.
func newConverter(name string) *converter {
	return &converter{
		doc:        &model.Document{Schema: model.SchemaVersion, Name: name, NextID: 1},
		ids:        map[string]string{},
		components: map[string]wire.ComponentMeta{},
		styleMeta:  map[string]wire.StyleMeta{},
		styles:     map[string]*model.Style{},
		warned:     map[string]bool{},
		counts:     map[string]int{},
	}
}

// addMeta merges the components and styles maps of a response.
func (c *converter) addMeta(comps map[string]wire.ComponentMeta, styles map[string]wire.StyleMeta) {
	for k, v := range comps {
		c.components[k] = v
	}
	for k, v := range styles {
		c.styleMeta[k] = v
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
