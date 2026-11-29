package common

import "designtool/internal/model"

// UsedVariables returns the IDs of the variables the element trees
// reference, plus the variables those alias, transitively.
func UsedVariables(doc *model.Document, els []*Element) map[string]bool {
	used := map[string]bool{}
	var walk func(e *Element)
	walk = func(e *Element) {
		for _, id := range styleVars(e.Style) {
			markVar(doc, id, used)
		}
		for _, c := range e.Children {
			walk(c)
		}
	}
	for _, e := range els {
		walk(e)
	}
	return used
}

// markVar marks id and the variables it aliases in any mode.
func markVar(doc *model.Document, id string, used map[string]bool) {
	if id == "" || used[id] {
		return
	}
	used[id] = true
	if v := doc.Variable(id); v != nil {
		for _, val := range v.Values {
			markVar(doc, val.Alias, used)
		}
	}
}

// styleVars lists every variable ID referenced by s.
func styleVars(s Style) []string {
	ids := []string{s.Width.Var, s.Height.Var, s.RadiusVar, s.OpacityVar}
	for _, b := range s.Backgrounds {
		ids = append(ids, b.ColorVar)
	}
	if s.Border != nil {
		ids = append(ids, s.Border.ColorVar, s.Border.WidthVar)
	}
	if s.Flex != nil {
		ids = append(ids, s.Flex.GapVar, s.Flex.PaddingVar)
	}
	if s.Text != nil {
		ids = append(ids, s.Text.ColorVar, s.Text.SizeVar)
	}
	return ids
}
