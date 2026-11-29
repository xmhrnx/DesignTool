// Package spec is a compact, forgiving description of a layer tree that
// AI agents (and templates) use to build whole screens in one call. It
// converts to and from model nodes.
package spec

// Node is one layer in spec form. Only Type is required; everything
// else has defaults. Sizes accept numbers or "hug"/"fill".
type Node struct {
	Type     string  `json:"type" description:"frame, group, section, rect, ellipse, line, polygon, star, vector, text, component, instance"`
	Name     string  `json:"name,omitempty"`
	ID       string  `json:"id,omitempty" description:"existing ID (read back only)"`
	X        float64 `json:"x,omitempty"`
	Y        float64 `json:"y,omitempty"`
	Width    any     `json:"width,omitempty" description:"number, 'hug' or 'fill'"`
	Height   any     `json:"height,omitempty" description:"number, 'hug' or 'fill'"`
	Rotation float64 `json:"rotation,omitempty"`
	Opacity  float64 `json:"opacity,omitempty"`
	Hidden   bool    `json:"hidden,omitempty"`

	Fill     any     `json:"fill,omitempty" description:"color '#rrggbb[aa]', or {type:'linear', angle, stops:['#..','#..']}, or a list of those"`
	Stroke   string  `json:"stroke,omitempty"`
	StrokeW  float64 `json:"strokeWidth,omitempty"`
	StrokeAt string  `json:"strokeAlign,omitempty" description:"inside, center, outside"`
	Radius   any     `json:"radius,omitempty" description:"number or [tl,tr,br,bl]"`
	Shadow   any     `json:"shadow,omitempty" description:"{x,y,blur,spread,color} or a list, or 'sm'/'md'/'lg'"`
	Blur     float64 `json:"blur,omitempty"`
	Clip     *bool   `json:"clip,omitempty"`

	// Auto layout (frames).
	Layout   string  `json:"layout,omitempty" description:"row, column or grid"`
	Columns  int     `json:"columns,omitempty" description:"grid: number of equal columns"`
	Rows     int     `json:"rows,omitempty" description:"grid: rows (0: as many as needed)"`
	RowGap   float64 `json:"rowGap,omitempty" description:"gap between wrapped lines or grid rows"`
	Gap      any     `json:"gap,omitempty" description:"number or 'auto' (space between)"`
	Padding  any     `json:"padding,omitempty" description:"number, [v,h] or [t,r,b,l]"`
	Align    string  `json:"align,omitempty" description:"cross axis: start, center, end, stretch"`
	Justify  string  `json:"justify,omitempty" description:"main axis: start, center, end, between"`
	Wrap     bool    `json:"wrap,omitempty"`
	Absolute bool    `json:"absolute,omitempty" description:"ignore the parent's auto layout"`
	Grow     bool    `json:"grow,omitempty" description:"fill the parent's main axis"`

	// Text.
	Text          string  `json:"text,omitempty"`
	FontSize      float64 `json:"fontSize,omitempty"`
	FontWeight    any     `json:"fontWeight,omitempty" description:"100-900 or 'bold', 'semibold', 'medium'"`
	Font          string  `json:"font,omitempty"`
	Italic        bool    `json:"italic,omitempty"`
	LineHeight    float64 `json:"lineHeight,omitempty"`
	LetterSpacing float64 `json:"letterSpacing,omitempty" description:"extra px after each character; negative tightens"`
	TextAlign     string  `json:"textAlign,omitempty" description:"left, center, right"`
	Color         string  `json:"color,omitempty" description:"text color"`

	// Shapes.
	Points int     `json:"points,omitempty"`
	Inner  float64 `json:"inner,omitempty"`
	Path   string  `json:"path,omitempty" description:"SVG path data in the layer's box"`

	// Components.
	Component string            `json:"component,omitempty" description:"instances: component ID or name"`
	Props     map[string]string `json:"props,omitempty" description:"instances: component property values"`

	// Constraints (non auto layout parents): left, right, both, center, scale / top, bottom, both, center, scale.
	ConstrainH string `json:"constrainH,omitempty"`
	ConstrainV string `json:"constrainV,omitempty"`

	// Variable bindings: property -> variable name or ID.
	Bind map[string]string `json:"bind,omitempty"`

	Children []Node `json:"children,omitempty"`
}
