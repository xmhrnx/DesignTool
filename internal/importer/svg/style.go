package svg

import (
	"strconv"
	"strings"

	"designtool/internal/importer/svg/css"
	"designtool/internal/importer/svg/units"
	"designtool/internal/importer/svg/xmltree"
)

// props is the computed set of CSS properties of one element.
type props map[string]string

// inherited lists the properties children take from their parent.
var inherited = map[string]bool{
	"fill": true, "fill-opacity": true, "fill-rule": true, "stroke": true,
	"stroke-width": true, "stroke-linecap": true, "stroke-linejoin": true,
	"stroke-dasharray": true, "stroke-opacity": true, "stroke-miterlimit": true,
	"color": true, "visibility": true, "font-family": true, "font-size": true,
	"font-weight": true, "font-style": true, "text-anchor": true,
	"letter-spacing": true, "text-decoration": true, "clip-rule": true,
}

// presentation lists the attributes that are also CSS properties.
var presentation = map[string]bool{
	"opacity": true, "display": true, "clip-path": true, "mask": true,
	"filter": true, "stop-color": true, "stop-opacity": true,
}

// computeStyle cascades el's style: inherited values, then presentation
// attributes, then the style sheet, then the style attribute, then
// !important sheet rules.
func (c *converter) computeStyle(el *xmltree.Element, parent props) props {
	out := props{}
	for k, v := range parent {
		if inherited[k] {
			out[k] = v
		}
	}
	for k, v := range el.Attrs {
		if inherited[k] || presentation[k] {
			out.set(k, v, parent)
		}
	}
	normal, important := c.sheet.Match(el.Name, el.Attr("id"), strings.Fields(el.Attr("class")))
	for _, d := range normal {
		out.set(d.Name, d.Value, parent)
	}
	for _, d := range css.ParseDeclarations(el.Attr("style")) {
		out.set(d.Name, d.Value, parent)
	}
	for _, d := range important {
		out.set(d.Name, d.Value, parent)
	}
	return out
}

// set stores one declared value, resolving "inherit".
func (p props) set(name, value string, parent props) {
	value = strings.TrimSpace(value)
	if value != "inherit" {
		p[name] = value
		return
	}
	if v, ok := parent[name]; ok {
		p[name] = v
	} else {
		delete(p, name)
	}
}

// get returns a property or def when it is unset.
func (p props) get(name, def string) string {
	if v, ok := p[name]; ok && v != "" {
		return v
	}
	return def
}

// number returns a numeric property (a fraction for opacities), def
// when unset or malformed.
func (p props) number(name string, def float64) float64 {
	v, ok := p[name]
	if !ok {
		return def
	}
	return units.Fraction(v, def)
}

// opacity returns a 0-1 opacity property.
func (p props) opacity(name string) float64 {
	return min(1, max(0, p.number(name, 1)))
}

// fontSize returns the font size in pixels.
func (p props) fontSize() float64 {
	if v, ok := units.Length(p.get("font-size", "16"), 16); ok && v > 0 {
		return v
	}
	return 16
}

// fontWeight maps CSS weights to 100-900.
func (p props) fontWeight() int {
	switch w := p.get("font-weight", "normal"); w {
	case "normal":
		return 400
	case "bold", "bolder":
		return 700
	case "lighter":
		return 300
	default:
		if n, err := strconv.Atoi(w); err == nil && n >= 1 && n <= 1000 {
			return n
		}
		return 400
	}
}

// fontFamily returns the first family of the font-family list.
func (p props) fontFamily() string {
	first, _, _ := strings.Cut(p.get("font-family", ""), ",")
	return strings.Trim(strings.TrimSpace(first), `"'`)
}
