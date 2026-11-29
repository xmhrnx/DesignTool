package wire

// Group layout classes.
const (
	LayoutFreeform = "MSImmutableFreeformGroupLayout"
	LayoutInferred = "MSImmutableInferredGroupLayout"
	LayoutFlex     = "MSImmutableFlexGroupLayout"
)

// GroupLayout is how a group arranges its children: freeform, smart
// layout (inferred: Axis 0 horizontal, 1 vertical; LayoutAnchor 0
// start, 1 middle, 2 end) or stack layout (flex).
type GroupLayout struct {
	Class              string  `json:"_class"`
	Axis               int     `json:"axis"`
	LayoutAnchor       int     `json:"layoutAnchor"`
	FlexDirection      int     `json:"flexDirection"`
	JustifyContent     int     `json:"justifyContent"`
	AlignItems         int     `json:"alignItems"`
	AllGuttersGap      float64 `json:"allGuttersGap"`
	CrossAxisGutterGap float64 `json:"crossAxisGutterGap"`
	Wraps              bool    `json:"wraps"`
}
