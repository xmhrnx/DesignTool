package figma

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"designtool/internal/importer/figma/wire"
	"designtool/internal/model"
)

// propTypes maps Figma component property types.
var propTypes = map[string]model.PropType{
	"TEXT": model.PropText, "BOOLEAN": model.PropBoolean,
	"INSTANCE_SWAP": model.PropInstanceSwap, "VARIANT": model.PropVariant,
}

// refFields maps componentPropertyReferences keys to PropRefs fields.
var refFields = map[string]string{
	"characters": "characters", "visible": "visible", "mainComponent": "component",
}

// component copies what components, component sets and instances add:
// property definitions, variant values, the main component link and
// chosen property values. Every layer may reference properties.
func (c *converter) component(n *model.Node, f, parent *wire.Node) {
	switch n.Type {
	case model.TypeComponent, model.TypeComponentSet:
		n.ComponentDefs = c.propDefs(f.ComponentPropertyDefinitions)
		if meta, ok := c.components[f.ID]; ok {
			n.Description = meta.Description
		}
		if n.Type == model.TypeComponent && parent != nil && parent.Type == "COMPONENT_SET" {
			n.VariantProps = variantProps(f.Name)
		}
	case model.TypeInstance:
		if f.ComponentID != "" {
			n.ComponentID = placeholder + f.ComponentID
			n.Data["figmaComponentId"] = f.ComponentID
		}
		n.PropValues = c.propValues(f.ComponentProperties)
	}
}

// propRefs copies componentPropertyReferences of any layer.
func (c *converter) propRefs(n *model.Node, f *wire.Node) {
	for k, prop := range f.ComponentPropertyReferences {
		field, ok := refFields[k]
		if !ok {
			c.warnf("component property references to %q were skipped", k)
			continue
		}
		if n.PropRefs == nil {
			n.PropRefs = map[string]string{}
		}
		n.PropRefs[field] = propName(prop)
	}
}

// propDefs converts property definitions, sorted by name.
func (c *converter) propDefs(in map[string]wire.PropDef) []model.ComponentPropDef {
	keys := sortedKeys(in)
	out := make([]model.ComponentPropDef, 0, len(keys))
	for _, k := range keys {
		d := in[k]
		t, ok := propTypes[d.Type]
		if !ok {
			c.warnf("component properties of type %s were skipped", d.Type)
			continue
		}
		def := model.ComponentPropDef{Name: propName(k), Type: t, Default: rawString(d.DefaultValue)}
		if t == model.PropInstanceSwap && def.Default != "" {
			def.Default = placeholder + def.Default
		}
		def.Options = append(def.Options, d.VariantOptions...)
		out = append(out, def)
	}
	return out
}

// propValues converts an instance's chosen property values.
func (c *converter) propValues(in map[string]wire.PropValue) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		s := rawString(v.Value)
		if v.Type == "INSTANCE_SWAP" && s != "" {
			s = placeholder + s
		}
		out[propName(k)] = s
	}
	return out
}

// propName drops the "#12:3" suffix Figma appends to property names.
func propName(k string) string {
	if i := strings.LastIndexByte(k, '#'); i > 0 {
		return k[:i]
	}
	return k
}

// variantProps parses a variant name such as "Size=Large, State=Hover".
func variantProps(name string) map[string]string {
	out := map[string]string{}
	for _, part := range strings.Split(name, ",") {
		k, v, ok := strings.Cut(part, "=")
		if ok {
			out[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// rawString renders a JSON string, bool or number as text.
func rawString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		return strconv.FormatBool(b)
	}
	return string(raw)
}

// sortedKeys returns a map's keys in order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
