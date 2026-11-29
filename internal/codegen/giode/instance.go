package giode

import (
	"strconv"

	"designtool/internal/codegen/common"
	"designtool/internal/model"
)

// instance calls the component's function with the instance's property
// values and its own position and size.
func (w *writer) instance(el *common.Element, name string) (string, error) {
	comp := w.doc.Node(el.ComponentID)
	args := ""
	for _, d := range common.ExposedProps(comp) {
		v := common.PropValue(el.Node, d)
		if d.Type == model.PropBoolean {
			args += strconv.FormatBool(v != "false") + ", "
		} else {
			args += strconv.Quote(v) + ", "
		}
	}
	return name + "(" + args + stylesLit(layoutFields(el)) + ")", nil
}

// hasVisibleProp reports whether a component property controls el.
func (w *writer) hasVisibleProp(el *common.Element) bool {
	_, ok := w.visibleParam(el)
	return ok
}

// visibleParam returns the boolean parameter controlling el.
func (w *writer) visibleParam(el *common.Element) (string, bool) {
	if w.props == nil {
		return "", false
	}
	id, ok := w.props[el.Node.PropRefs["visible"]]
	return id, ok
}
