package tokens

import (
	"fmt"

	"designtool/internal/model"
)

// addVariables adds a token per variable under its collection's group.
func addVariables(root *group, doc *model.Document, mode string) error {
	paths := variablePaths(doc)
	for _, v := range doc.Variables {
		coll := doc.Collection(v.CollectionID)
		modeID := pickMode(coll, mode)
		val, ok := v.Values[modeID]
		if !ok {
			for _, any := range v.Values {
				val, ok = any, true
				break
			}
		}
		if !ok {
			return fmt.Errorf("tokens: variable %q has no value", v.Name)
		}
		value, err := tokenValue(val, paths)
		if err != nil {
			return fmt.Errorf("tokens: variable %q: %w", v.Name, err)
		}
		modes := map[string]any{}
		if coll != nil {
			for _, m := range coll.Modes {
				if mv, ok := v.Values[m.ID]; ok {
					if modes[m.Name], err = tokenValue(mv, paths); err != nil {
						return fmt.Errorf("tokens: variable %q: %w", v.Name, err)
					}
				}
			}
		}
		tok := token{Type: varType(v.Type), Value: value, Description: v.Description,
			Extensions: map[string]any{ExtensionKey: map[string]any{"modes": modes}}}
		if err := root.add(paths[v.ID], tok); err != nil {
			return fmt.Errorf("tokens: %w", err)
		}
	}
	return nil
}

// variablePaths maps variable IDs to their token paths.
func variablePaths(doc *model.Document) map[string][]string {
	out := make(map[string][]string, len(doc.Variables))
	for _, v := range doc.Variables {
		prefix := ""
		if c := doc.Collection(v.CollectionID); c != nil {
			prefix = c.Name
		}
		out[v.ID] = splitPath(prefix, v.Name)
	}
	return out
}

// pickMode returns the ID of the mode named name in c, else its default.
func pickMode(c *model.VariableCollection, name string) string {
	if c == nil {
		return ""
	}
	for _, m := range c.Modes {
		if m.Name == name || m.ID == name {
			return m.ID
		}
	}
	return c.DefaultMode
}

// tokenValue writes a value; aliases become references.
func tokenValue(v model.Value, paths map[string][]string) (any, error) {
	if v.Alias != "" {
		p, ok := paths[v.Alias]
		if !ok {
			return nil, fmt.Errorf("alias to unknown variable %q", v.Alias)
		}
		return "{" + joinPath(p) + "}", nil
	}
	switch v.Kind() {
	case model.VarColor:
		return v.Color.Hex(), nil
	case model.VarNumber:
		return v.Number, nil
	case model.VarBoolean:
		return v.Bool, nil
	}
	return v.String, nil
}

// varType maps a variable type to a token type.
func varType(t model.VarType) string {
	switch t {
	case model.VarColor:
		return "color"
	case model.VarNumber:
		return "number"
	case model.VarBoolean:
		return "boolean"
	}
	return "string"
}
