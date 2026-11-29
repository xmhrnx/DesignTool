package sketch

import (
	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// symbolMaster registers a component under its symbol ID.
func (c *converter) symbolMaster(n *model.Node, l *wire.Layer) {
	n.Data["sketchSymbolId"] = l.SymbolID
	if l.SymbolID == "" {
		c.count("%d symbol masters had no symbol ID; no instance can use them")
		return
	}
	if _, dup := c.masters[l.SymbolID]; dup {
		c.warnf("symbol %s is defined more than once; instances use the first master", l.SymbolID)
		return
	}
	c.masters[l.SymbolID] = &master{node: n, includeBackground: l.IncludeBackgroundColorInInstance}
}

// symbolInstance queues an instance; its master may be on a later page.
func (c *converter) symbolInstance(n *model.Node, l *wire.Layer) {
	n.Data["sketchSymbolId"] = l.SymbolID
	c.pending[n] = &pending{symbolID: l.SymbolID, overrides: l.OverrideValues}
	c.instances = append(c.instances, n)
}
