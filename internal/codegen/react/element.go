package react

import (
	"designtool/internal/codegen/common"
)

// element writes el and its subtree as JSX at depth. merge marks a
// component's root, which takes the className and style props.
func (w *writer) element(el *common.Element, depth int, merge bool) error {
	if prop, ok := w.visibleProp(el); ok {
		w.line(depth, "{"+prop+" && (")
		if err := w.elementBody(el, depth+1, merge); err != nil {
			return err
		}
		w.line(depth, ")}")
		return nil
	}
	if el.Style.Hidden {
		return nil
	}
	return w.elementBody(el, depth, merge)
}

// visibleProp returns the boolean prop controlling el's visibility.
func (w *writer) visibleProp(el *common.Element) (string, bool) {
	id, ok := w.props[el.Node.PropRefs["visible"]]
	return id, ok && w.props != nil
}

// elementBody writes el regardless of visibility.
func (w *writer) elementBody(el *common.Element, depth int, merge bool) error {
	if name, ok := w.compNames[el.ComponentID]; ok && el.IsInstance() {
		return w.instance(el, name, depth)
	}
	attrs, err := w.attrs(el, w.ctx.Declarations(el), merge)
	if err != nil {
		return err
	}
	switch el.Kind {
	case common.KindText:
		return w.text(el, attrs, depth)
	case common.KindShape:
		w.svg(el, attrs, depth)
		return nil
	}
	if len(el.Children) == 0 {
		w.line(depth, "<div"+attrs+" />")
		return nil
	}
	w.line(depth, "<div"+attrs+">")
	for _, c := range el.Children {
		if err := w.element(c, depth+1, false); err != nil {
			return err
		}
	}
	w.line(depth, "</div>")
	return nil
}

// text writes a text layer; a text property replaces its content.
func (w *writer) text(el *common.Element, attrs string, depth int) error {
	tag := common.TextTag(el.Style.Text.Size)
	content := ""
	if id, ok := w.props[el.Node.PropRefs["characters"]]; ok && w.props != nil {
		content = id
	} else {
		s, err := jsString(el.Style.Text.Content)
		if err != nil {
			return err
		}
		content = s
	}
	w.line(depth, "<"+tag+attrs+">{"+content+"}</"+tag+">")
	return nil
}
