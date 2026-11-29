package react

import (
	"strconv"

	"designtool/internal/codegen/common"
	"designtool/internal/model"
)

// instance writes <Name prop={...} /> with the instance's own position
// and size passed as style (or className).
func (w *writer) instance(el *common.Element, name string, depth int) error {
	comp := w.doc.Node(el.ComponentID)
	s := ""
	for _, d := range common.ExposedProps(comp) {
		v := common.PropValue(el.Node, d)
		if d.Type == model.PropBoolean {
			s += " " + common.PropIdent(d.Name) + "={" + strconv.FormatBool(v != "false") + "}"
			continue
		}
		q, err := jsString(v)
		if err != nil {
			return err
		}
		s += " " + common.PropIdent(d.Name) + "={" + q + "}"
	}
	attrs, err := w.attrs(el, w.ctx.LayoutDecls(el), false)
	if err != nil {
		return err
	}
	w.line(depth, "<"+name+s+attrs+" />")
	return nil
}
