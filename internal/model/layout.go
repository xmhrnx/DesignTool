package model

// LayoutMode turns a frame into an auto layout container.
type LayoutMode string

// Layout modes.
const (
	LayoutNone       LayoutMode = "NONE"
	LayoutHorizontal LayoutMode = "HORIZONTAL"
	LayoutVertical   LayoutMode = "VERTICAL"
	// LayoutGridMode places children in the cells of equal columns, row
	// by row, like a CSS grid.
	LayoutGridMode LayoutMode = "GRID"
)

// LayoutAlign places children along an axis.
type LayoutAlign string

// Alignments; SpaceBetween only applies to the primary axis and
// Stretch only to the counter axis.
const (
	AlignStart        LayoutAlign = "MIN"
	AlignCenter       LayoutAlign = "CENTER"
	AlignEnd          LayoutAlign = "MAX"
	AlignSpaceBetween LayoutAlign = "SPACE_BETWEEN"
	AlignStretch      LayoutAlign = "STRETCH"
	AlignBaseline     LayoutAlign = "BASELINE"
)

// Sizing says how a layer is sized along one axis.
type Sizing string

// Sizing modes.
const (
	SizingFixed Sizing = "FIXED"
	SizingHug   Sizing = "HUG"
	SizingFill  Sizing = "FILL"
)

// Padding is space inside a frame's edges.
type Padding struct {
	Top    float64 `json:"top,omitempty"`
	Right  float64 `json:"right,omitempty"`
	Bottom float64 `json:"bottom,omitempty"`
	Left   float64 `json:"left,omitempty"`
}

// UniformPadding is the same padding on every side.
func UniformPadding(v float64) Padding { return Padding{v, v, v, v} }

// AutoLayout is the flex-like layout of a frame's children.
type AutoLayout struct {
	Mode         LayoutMode  `json:"mode"`
	Gap          float64     `json:"gap,omitempty"`
	CounterGap   float64     `json:"counterGap,omitempty"` // between wrapped lines
	Padding      Padding     `json:"padding,omitzero"`
	PrimaryAlign LayoutAlign `json:"primaryAlign,omitempty"`
	CounterAlign LayoutAlign `json:"counterAlign,omitempty"`
	Wrap         bool        `json:"wrap,omitempty"`
	Reverse      bool        `json:"reverse,omitempty"` // last child on top (z-order)
	// Grid mode: the number of columns (at least 1) and of rows (0 for as
	// many as the children need). CounterGap is the row gap.
	Columns int `json:"columns,omitempty"`
	Rows    int `json:"rows,omitempty"`
}

// IsGrid reports whether the layout is a grid.
func (l *AutoLayout) IsGrid() bool { return l != nil && l.Mode == LayoutGridMode }

// LayoutChild is how a layer behaves inside an auto layout parent.
type LayoutChild struct {
	SizingH  Sizing  `json:"sizingH,omitempty"`
	SizingV  Sizing  `json:"sizingV,omitempty"`
	Absolute bool    `json:"absolute,omitempty"`
	MinW     float64 `json:"minW,omitempty"`
	MaxW     float64 `json:"maxW,omitempty"`
	MinH     float64 `json:"minH,omitempty"`
	MaxH     float64 `json:"maxH,omitempty"`
}

// LayoutGridKind is the kind of a layout grid overlay.
type LayoutGridKind string

// Layout grid kinds.
const (
	GridColumns LayoutGridKind = "COLUMNS"
	GridRows    LayoutGridKind = "ROWS"
	GridSquare  LayoutGridKind = "GRID"
)

// LayoutGrid is a column, row or square grid drawn over a frame.
type LayoutGrid struct {
	Kind   LayoutGridKind `json:"kind"`
	Count  int            `json:"count,omitempty"`
	Size   float64        `json:"size,omitempty"` // cell size for GRID, track size for fixed tracks
	Gutter float64        `json:"gutter,omitempty"`
	Margin float64        `json:"margin,omitempty"`
	Color  Color          `json:"color,omitzero"`
	Hidden bool           `json:"hidden,omitempty"`
}
