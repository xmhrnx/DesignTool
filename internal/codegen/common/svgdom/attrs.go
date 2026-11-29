package svgdom

import "strings"

// Attr is one attribute with its SVG (hyphenated) name.
type Attr struct {
	Name, Value string
}

// jsxNames are the attributes whose React names are not a plain
// camelCasing of the SVG name.
var jsxNames = map[string]string{
	"class":       "className",
	"xmlns:xlink": "xmlnsXlink",
	"xml:space":   "xmlSpace",
}

// AttrName spells an attribute name for the flavor.
func AttrName(name string, f Flavor) string {
	if f != JSX {
		return name
	}
	if v, ok := jsxNames[name]; ok {
		return v
	}
	if strings.HasPrefix(name, "data-") || strings.HasPrefix(name, "aria-") {
		return name
	}
	parts := strings.Split(name, "-")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}
