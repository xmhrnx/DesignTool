package sketch

import (
	"encoding/json"
	"fmt"
	"strings"

	"designtool/internal/importer/sketch/wire"
	"designtool/internal/model"
)

// overrideText is the override property of a text layer's content.
const overrideText = "stringValue"

// applyOverrides applies an instance's override values to the copied
// layers they name. Text overrides are applied; others are counted.
func (c *converter) applyOverrides(inst *model.Node, ovs []wire.OverrideValue) {
	for _, ov := range ovs {
		i := strings.LastIndexByte(ov.OverrideName, '_')
		if i < 0 {
			c.warnf("override %q names no property and was skipped", ov.OverrideName)
			continue
		}
		path, prop := ov.OverrideName[:i], ov.OverrideName[i+1:]
		if prop != overrideText {
			c.count(fmt.Sprintf("%%d overrides of %s were not imported", strings.ReplaceAll(prop, "%", "%%")))
			continue
		}
		target := findPath(inst, strings.Split(path, "/"))
		if target == nil {
			c.count("%d overrides name layers that are not in their symbol and were skipped")
			continue
		}
		var s string
		if err := json.Unmarshal(ov.Value, &s); err != nil {
			c.warnf("text override %s: %v; skipped", ov.OverrideName, err)
			continue
		}
		if target.Text == nil {
			c.count("%d text overrides name layers that are not text and were skipped")
			continue
		}
		target.Text.Characters = s
		target.MarkOverride("text")
	}
}

// findPath follows Sketch object IDs down from root: each ID names a
// layer inside the one found for the previous ID (nested instances).
func findPath(root *model.Node, ids []string) *model.Node {
	cur := root
	for _, id := range ids {
		var found *model.Node
		model.WalkAll(cur.Children, func(k *model.Node) bool {
			if found != nil {
				return false
			}
			if k.Data["sketchId"] == id {
				found = k
				return false
			}
			return true
		})
		if found == nil {
			return nil
		}
		cur = found
	}
	return cur
}
