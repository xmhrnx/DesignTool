package css

import (
	"sort"
	"strings"

	"designtool/internal/codegen/common/format"
	"designtool/internal/codegen/common/naming"
	"designtool/internal/model"
)

// VariablesCSS writes the used variables as custom properties: default
// mode values on :root, other modes in [data-mode~="name"] blocks. Number
// values are unitless; lengths multiply them by 1px where used. It
// returns "" when nothing is used.
func (c Context) VariablesCSS(doc *model.Document, used map[string]bool) string {
	root := []Decl{}
	modes := map[string][]Decl{}
	for _, v := range doc.Variables {
		if !used[v.ID] || v.Type == model.VarString || v.Type == model.VarBoolean {
			continue
		}
		coll := doc.Collection(v.CollectionID)
		for modeID, val := range v.Values {
			decl := Decl{"--" + c.VarNames[v.ID], c.valueCSS(val)}
			if coll == nil || modeID == coll.DefaultMode {
				root = append(root, decl)
				continue
			}
			name := modeName(coll, modeID)
			modes[name] = append(modes[name], decl)
		}
	}
	if len(root) == 0 && len(modes) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(Rule(":root", sorted(root)))
	names := make([]string, 0, len(modes))
	for name := range modes {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		b.WriteString(Rule(`[data-mode~="`+name+`"]`, sorted(modes[name])))
	}
	return b.String()
}

// valueCSS writes one variable value.
func (c Context) valueCSS(v model.Value) string {
	switch {
	case v.Alias != "":
		if name, ok := c.VarNames[v.Alias]; ok {
			return "var(--" + name + ")"
		}
		return "initial"
	case v.Kind() == model.VarColor:
		return v.Color.CSS()
	}
	return format.Num(v.Number)
}

func modeName(c *model.VariableCollection, id string) string {
	for _, m := range c.Modes {
		if m.ID == id {
			return naming.KebabCase(m.Name)
		}
	}
	return naming.KebabCase(id)
}

func sorted(d []Decl) []Decl {
	sort.Slice(d, func(i, j int) bool { return d[i].Prop < d[j].Prop })
	return d
}
