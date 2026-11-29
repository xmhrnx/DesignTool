package giode

import (
	"strconv"
	"strings"

	"designtool/internal/codegen/common"
)

// element returns the Go expression building el, or "" for a hidden
// layer. merge makes it a component root that merges the layout
// parameter into its styles.
func (w *writer) element(el *common.Element, merge bool) (string, error) {
	if el.Style.Hidden && !w.hasVisibleProp(el) {
		return "", nil
	}
	if name, ok := w.compNames[el.ComponentID]; ok && el.IsInstance() && !merge {
		return w.instance(el, name)
	}
	layout := layoutFields(el)
	switch el.Kind {
	case common.KindText:
		return w.text(el, layout, merge), nil
	case common.KindShape:
		expr, err := canvas(el, layout)
		return w.wrapMerge(expr, merge), err
	}
	kids, err := w.children(el)
	if err != nil {
		return "", err
	}
	ctor := "giode.Box"
	if f := el.Style.Flex; f != nil {
		ctor = "giode.Row"
		if f.Column {
			ctor = "giode.Stack"
		}
		if f.Grid {
			ctor = "giode.Grid"
		}
	}
	return ctor + "(" + w.styles(append(layout, boxFields(el)...), merge) + kids + ")", nil
}

// children writes ",\nchild" for each visible child.
func (w *writer) children(el *common.Element) (string, error) {
	var b strings.Builder
	for _, c := range el.Children {
		expr, err := w.element(c, false)
		if err != nil {
			return "", err
		}
		if expr == "" {
			continue
		}
		if prop, ok := w.visibleParam(c); ok {
			w.usesShowIf = true
			expr = "showIf(" + prop + ", " + expr + ")"
		}
		b.WriteString(",\n" + expr)
	}
	if b.Len() > 0 {
		b.WriteString(",\n")
	}
	return b.String(), nil
}

// styles writes the literal, merged with the layout parameter for a
// component root.
func (w *writer) styles(fields []field, merge bool) string {
	lit := stylesLit(fields)
	if !merge {
		return lit
	}
	w.usesStyles = true
	return "styles.Merge(" + lit + ", layout)"
}

// wrapMerge puts a component root that cannot take merged styles itself
// into a Box that does.
func (w *writer) wrapMerge(expr string, merge bool) string {
	if !merge {
		return expr
	}
	return "giode.Box(" + w.styles(nil, true) + ", " + expr + ")"
}

// text writes giode.Text, inside a Box when it needs positioning or a
// size, which Giode applies to boxes.
func (w *writer) text(el *common.Element, layout []field, merge bool) string {
	content := strconv.Quote(el.Style.Text.Content)
	if id, ok := w.props[el.Node.PropRefs["characters"]]; ok && w.props != nil {
		content = id
	}
	expr := "giode.Text(" + content + ", " + stylesLit(textFields(el.Style)) + ")"
	if len(layout) == 0 && !merge {
		return expr
	}
	return "giode.Box(" + w.styles(layout, merge) + ", " + expr + ")"
}
