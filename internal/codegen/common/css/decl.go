package css

import "designtool/internal/codegen/common"

// Decl is one CSS declaration.
type Decl struct {
	Prop, Value string
}

// Context carries what declarations need beyond the style itself.
type Context struct {
	// VarNames maps variable IDs to custom property names (without the
	// leading "--"); see common.VariableNames.
	VarNames map[string]string
}

// Declarations returns every declaration for el: layout first, then
// visuals.
func (c Context) Declarations(el *common.Element) []Decl {
	return append(c.LayoutDecls(el), c.VisualDecls(el)...)
}

// LayoutDecls places and sizes el in its parent: position, offsets,
// size, flex-child behavior and transform.
func (c Context) LayoutDecls(el *common.Element) []Decl {
	var d []Decl
	d = c.position(el, d)
	d = c.size(el.Style, d)
	return transform(el.Style, d)
}

// VisualDecls is everything else: the flex container, paints, border,
// radii, effects, opacity, clipping and typography.
func (c Context) VisualDecls(el *common.Element) []Decl {
	var d []Decl
	d = c.flex(el.Style, d)
	switch el.Kind {
	case common.KindText:
		d = c.text(el.Style, d)
	case common.KindBox:
		d = c.backgrounds(el.Style, d)
		d = c.outline(el.Style, d)
		d = c.radius(el.Style, d)
	}
	d = c.effects(el, d)
	if el.Style.Clip {
		d = append(d, Decl{"overflow", "hidden"})
	}
	return d
}
