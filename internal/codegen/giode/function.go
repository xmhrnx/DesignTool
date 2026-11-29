package giode

import (
	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/naming"
	"designtool/internal/model"
)

// paramReserved are identifiers generated functions use themselves.
var paramReserved = []string{"layout", "p", "path", "styles", "giode", "showIf"}

// showIfFunc is the helper boolean visibility properties use.
const showIfFunc = `
// showIf returns el when show is set, and an element taking no space
// otherwise.
func showIf(show bool, el giode.Element) giode.Element {
	if show {
		return el
	}
	return giode.Box(giode.Styles{Display: giode.DisplayNone})
}
`

// function writes one function returning giode.Element.
func (w *writer) function(f common.Func) error {
	w.props = nil
	params := ""
	doc := "// " + f.Name + " renders the layer " + quoteName(f.El.Node) + ".\n"
	if f.Comp != nil {
		params = w.params(f.Comp)
		doc = "// " + f.Name + " renders the component " + quoteName(f.Comp) +
			"; layout overrides its position and size.\n"
	}
	body, err := w.element(f.El, f.Comp != nil)
	if err != nil {
		return err
	}
	if body == "" {
		body = "giode.Box(giode.Styles{Display: giode.DisplayNone})"
	}
	w.out.WriteString("\n" + doc + "func " + f.Name + "(" + params + ") giode.Element {\nreturn " + body + "\n}\n")
	return nil
}

// params writes the parameter list of a component and sets w.props.
func (w *writer) params(comp *model.Node) string {
	names := naming.NewNamer("")
	for _, r := range paramReserved {
		names.Reserve(r)
	}
	w.props = map[string]string{}
	s := ""
	for _, d := range common.ExposedProps(comp) {
		id := names.Unique(common.PropIdent(d.Name))
		w.props[d.Name] = id
		typ := "string"
		if d.Type == model.PropBoolean {
			typ = "bool"
		}
		s += id + " " + typ + ", "
	}
	return s + "layout giode.Styles"
}

// quoteName quotes a layer name for a comment.
func quoteName(n *model.Node) string {
	return "“" + n.Name + "”"
}
