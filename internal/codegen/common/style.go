package common

// Style is the resolved, target-neutral look of one layer.
type Style struct {
	Position PositionMode
	// X and Y are the offset in the parent's box, for PosAbsolute.
	X, Y float64
	// ParentPadding is the auto layout padding of the parent, which
	// some targets measure absolute offsets from.
	ParentPadding [4]float64

	Width, Height          Size
	MinW, MaxW, MinH, MaxH float64
	// Grow is set for FILL along the parent's main axis, Stretch for
	// FILL along its cross axis.
	Grow, Stretch bool

	// Backgrounds are top-most first, as in CSS.
	Backgrounds []Background
	Border      *Border
	// Radii are top-left, top-right, bottom-right, bottom-left;
	// RadiusVar binds all four.
	Radii     [4]float64
	RadiusVar string
	Shadows   []Shadow
	// Blur is a layer blur radius, BackdropBlur a background blur.
	Blur, BackdropBlur float64

	Opacity    float64
	OpacityVar string
	Rotation   float64
	FlipX      bool
	FlipY      bool
	BlendMode  string // CSS mix-blend-mode, "" for normal
	Clip       bool
	Hidden     bool
	// Container is set when the layer has children positioned in it.
	Container bool

	Text *Typography
	Flex *Flex
	// InGrid is set for children placed by a grid parent.
	InGrid bool
	// Modes lists the variable mode names chosen on this layer.
	Modes []string
}

// HasRadius reports whether any corner is rounded.
func (s Style) HasRadius() bool {
	return s.RadiusVar != "" || s.Radii != [4]float64{}
}

// UniformRadius reports whether all corners share one radius.
func (s Style) UniformRadius() bool {
	r := s.Radii
	return r[0] == r[1] && r[1] == r[2] && r[2] == r[3]
}
