package model

// StyleType is the kind of a shared style.
type StyleType string

// Style kinds.
const (
	StyleFill   StyleType = "FILL"
	StyleText   StyleType = "TEXT"
	StyleEffect StyleType = "EFFECT"
	StyleGrid   StyleType = "GRID"
)

// Style is a named, reusable set of paints, typography or effects.
type Style struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Type        StyleType    `json:"type"`
	Paints      []Paint      `json:"paints,omitempty"`
	Text        *TextStyle   `json:"text,omitempty"`
	Effects     []Effect     `json:"effects,omitempty"`
	Grids       []LayoutGrid `json:"grids,omitempty"`
	Description string       `json:"description,omitempty"`
}
