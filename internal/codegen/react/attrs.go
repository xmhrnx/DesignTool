package react

import (
	"html"

	"designtool/internal/codegen/common"
	"designtool/internal/codegen/common/css"
)

// attrs writes the className/style and data attributes of an element
// with decls. merge adds the component's className and style props.
func (w *writer) attrs(el *common.Element, decls []css.Decl, merge bool) (string, error) {
	var s string
	if w.opts.CSSModules {
		s = w.moduleAttrs(el, decls, merge)
	} else {
		inline, err := w.inlineAttrs(decls, merge)
		if err != nil {
			return "", err
		}
		s = inline
	}
	if m := css.ModeAttr(el.Style.Modes); m != "" {
		s += ` data-mode="` + html.EscapeString(m) + `"`
	}
	return s, nil
}

// inlineAttrs writes a style object.
func (w *writer) inlineAttrs(decls []css.Decl, merge bool) (string, error) {
	var extra []string
	if merge {
		extra = append(extra, "...style")
	}
	obj, err := styleObject(decls, extra...)
	if err != nil {
		return "", err
	}
	s := ""
	if obj != "" {
		s = " style={{ " + obj + " }}"
	}
	if merge {
		s += " className={className}"
	}
	return s, nil
}

// moduleAttrs adds a CSS module rule and references it.
func (w *writer) moduleAttrs(el *common.Element, decls []css.Decl, merge bool) string {
	ref := `styles["` + el.Class + `"]`
	if len(decls) > 0 {
		w.rules = append(w.rules, css.Rule("."+el.Class, decls))
	} else {
		ref = ""
	}
	switch {
	case merge && ref != "":
		return " className={[" + ref + ", className].filter(Boolean).join(\" \")} style={style}"
	case merge:
		return " className={className} style={style}"
	case ref != "":
		return " className={" + ref + "}"
	}
	return ""
}
