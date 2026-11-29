package model

import "designtool/internal/geom"

// BlendMode is how a layer composites over what is below it.
type BlendMode string

// Blend modes (CSS names).
const (
	BlendNormal   BlendMode = "NORMAL"
	BlendMultiply BlendMode = "MULTIPLY"
	BlendScreen   BlendMode = "SCREEN"
	BlendOverlay  BlendMode = "OVERLAY"
	BlendDarken   BlendMode = "DARKEN"
	BlendLighten  BlendMode = "LIGHTEN"
)

// Node is one layer. Every layer kind shares this struct; the fields a
// kind doesn't use stay empty. X and Y are relative to the parent; the
// box (X, Y, W, H) is rotated by Rotation degrees clockwise around its
// center.
type Node struct {
	ID       string   `json:"id"`
	Type     NodeType `json:"type"`
	Name     string   `json:"name"`
	X        float64  `json:"x"`
	Y        float64  `json:"y"`
	W        float64  `json:"width"`
	H        float64  `json:"height"`
	Rotation float64  `json:"rotation,omitempty"`
	FlipX    bool     `json:"flipX,omitempty"`
	FlipY    bool     `json:"flipY,omitempty"`

	Hidden    bool      `json:"hidden,omitempty"`
	Locked    bool      `json:"locked,omitempty"`
	Opacity   *float64  `json:"opacity,omitempty"` // nil is 1
	BlendMode BlendMode `json:"blendMode,omitempty"`

	Fills        []Paint     `json:"fills,omitempty"`
	Strokes      []Paint     `json:"strokes,omitempty"`
	Stroke       Stroke      `json:"stroke,omitzero"`
	CornerRadius float64     `json:"cornerRadius,omitempty"`
	CornerRadii  *[4]float64 `json:"cornerRadii,omitempty"` // tl, tr, br, bl
	Effects      []Effect    `json:"effects,omitempty"`
	ClipContent  bool        `json:"clipContent,omitempty"`

	// Shapes.
	PointCount  int        `json:"pointCount,omitempty"`  // polygons and stars
	InnerRadius float64    `json:"innerRadius,omitempty"` // stars, 0-1
	PathData    string     `json:"pathData,omitempty"`    // vectors: SVG path in the node's box
	EvenOdd     bool       `json:"evenOdd,omitempty"`
	Connector   *Connector `json:"connector,omitempty"` // vectors that join two layers

	Text *Text `json:"text,omitempty"`

	Layout      *AutoLayout  `json:"layout,omitempty"`
	LayoutChild LayoutChild  `json:"layoutChild,omitzero"`
	Constraints Constraints  `json:"constraints,omitzero"`
	LayoutGrids []LayoutGrid `json:"layoutGrids,omitempty"`

	// Components and instances.
	ComponentID   string             `json:"componentId,omitempty"` // instances: the main component
	SourceID      string             `json:"sourceId,omitempty"`    // instance children: the component layer they mirror
	Overrides     []string           `json:"overrides,omitempty"`   // instance children: properties changed locally
	VariantProps  map[string]string  `json:"variantProps,omitempty"`
	ComponentDefs []ComponentPropDef `json:"componentProps,omitempty"` // components: declared properties
	PropValues    map[string]string  `json:"propValues,omitempty"`     // instances: chosen property values
	PropRefs      map[string]string  `json:"propRefs,omitempty"`       // component children: field -> property name

	// Variables bound to properties: property name -> variable ID.
	Bindings map[string]string `json:"bindings,omitempty"`
	// Variable mode chosen for this subtree: collection ID -> mode ID.
	VariableModes map[string]string `json:"variableModes,omitempty"`

	FillStyleID   string `json:"fillStyleId,omitempty"`
	EffectStyleID string `json:"effectStyleId,omitempty"`

	Interactions []Interaction     `json:"interactions,omitempty"`
	Exports      []ExportSetting   `json:"exports,omitempty"`
	Description  string            `json:"description,omitempty"`
	Data         map[string]string `json:"data,omitempty"` // free-form metadata for tools and agents

	Children []*Node `json:"children,omitempty"`

	parent *Node
	rev    uint64
}

// Parent returns the containing layer, nil for top-level layers.
func (n *Node) Parent() *Node { return n.parent }

// Rev is a revision that changes whenever the node or anything inside it
// changes; renderers cache by it.
func (n *Node) Rev() uint64 { return n.rev }

// Bounds is the node's unrotated box in parent coordinates.
func (n *Node) Bounds() geom.Rect { return geom.Rect{X: n.X, Y: n.Y, W: n.W, H: n.H} }

// LocalTransform maps the node's own coordinates (origin at its top
// left) to its parent's.
func (n *Node) LocalTransform() geom.Affine {
	m := geom.Translate(n.X, n.Y)
	if n.Rotation != 0 || n.FlipX || n.FlipY {
		c := geom.Vec{X: n.W / 2, Y: n.H / 2}
		m = m.Mul(geom.Translate(c.X, c.Y)).Mul(geom.Rotate(n.Rotation))
		sx, sy := 1.0, 1.0
		if n.FlipX {
			sx = -1
		}
		if n.FlipY {
			sy = -1
		}
		m = m.Mul(geom.Scale(sx, sy)).Mul(geom.Translate(-c.X, -c.Y))
	}
	return m
}

// WorldTransform maps the node's own coordinates to page coordinates.
func (n *Node) WorldTransform() geom.Affine {
	m := n.LocalTransform()
	for p := n.parent; p != nil; p = p.parent {
		m = p.LocalTransform().Mul(m)
	}
	return m
}

// WorldBounds is the axis-aligned box of the node on the page.
func (n *Node) WorldBounds() geom.Rect {
	return n.WorldTransform().BoundsOf(geom.Rect{W: n.W, H: n.H})
}

// EffectiveOpacity returns the layer opacity, 1 when unset.
func (n *Node) EffectiveOpacity() float64 {
	if n.Opacity == nil {
		return 1
	}
	return *n.Opacity
}

// SetOpacity sets the layer opacity; 1 clears it.
func (n *Node) SetOpacity(v float64) {
	if v >= 1 {
		n.Opacity = nil
		return
	}
	v = max(0, v)
	n.Opacity = &v
}

// Radii returns the corner radii clockwise from the top left.
func (n *Node) Radii() [4]float64 {
	if n.CornerRadii != nil {
		return *n.CornerRadii
	}
	r := n.CornerRadius
	return [4]float64{r, r, r, r}
}

// HasAutoLayout reports whether the node lays out its children.
func (n *Node) HasAutoLayout() bool {
	return n.Layout != nil && n.Layout.Mode != LayoutNone && n.Layout.Mode != ""
}

// InAutoLayout reports whether the node's position is set by its parent.
func (n *Node) InAutoLayout() bool {
	return n.parent != nil && n.parent.HasAutoLayout() && !n.LayoutChild.Absolute
}

// Touch marks the node and its ancestors as changed.
func (n *Node) Touch(rev uint64) {
	for p := n; p != nil; p = p.parent {
		p.rev = rev
	}
}

// IsOverridden reports whether an instance child changed prop locally.
func (n *Node) IsOverridden(prop string) bool {
	for _, o := range n.Overrides {
		if o == prop {
			return true
		}
	}
	return false
}

// MarkOverride records prop as changed on an instance child.
func (n *Node) MarkOverride(prop string) {
	if n.SourceID == "" || n.IsOverridden(prop) {
		return
	}
	n.Overrides = append(n.Overrides, prop)
}
