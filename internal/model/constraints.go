package model

// Constraint says how a child follows its parent frame when it resizes.
type Constraint string

// Constraints; Start is left/top, End is right/bottom.
const (
	ConstraintStart  Constraint = "MIN"
	ConstraintEnd    Constraint = "MAX"
	ConstraintBoth   Constraint = "STRETCH"
	ConstraintCenter Constraint = "CENTER"
	ConstraintScale  Constraint = "SCALE"
)

// Constraints pairs the horizontal and vertical constraint.
type Constraints struct {
	H Constraint `json:"h,omitempty"`
	V Constraint `json:"v,omitempty"`
}
