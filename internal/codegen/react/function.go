package react

import (
	"strconv"

	"designtool/internal/codegen/common"
	"designtool/internal/model"
)

// function writes one exported function component.
func (w *writer) function(f common.Func) error {
	w.props = nil
	params := "()"
	if f.Comp != nil {
		params = w.componentProps(f)
	}
	w.out.WriteString("export function " + f.Name + params + " {\n")
	w.line(1, "return (")
	if err := w.element(f.El, 2, f.Comp != nil); err != nil {
		return err
	}
	w.line(1, ");")
	w.out.WriteString("}\n\n")
	return nil
}

// componentProps writes the props interface of a main component and
// returns the destructured parameter list; it also sets w.props.
func (w *writer) componentProps(f common.Func) string {
	w.props = map[string]string{}
	iface := f.Name + "Props"
	w.out.WriteString("export interface " + iface + " {\n")
	params := "{ "
	for _, d := range common.ExposedProps(f.Comp) {
		id := common.PropIdent(d.Name)
		w.props[d.Name] = id
		typ, def := "string", strconv.Quote(d.Default)
		if d.Type == model.PropBoolean {
			typ, def = "boolean", strconv.FormatBool(d.Default != "false")
		}
		w.line(1, id+"?: "+typ+";")
		params += id + " = " + def + ", "
	}
	w.line(1, "className?: string;")
	w.line(1, "style?: React.CSSProperties;")
	w.out.WriteString("}\n\n")
	return "(" + params + "className, style }: " + iface + ")"
}
