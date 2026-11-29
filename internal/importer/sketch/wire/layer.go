package wire

import "encoding/json"

// Boolean operations of a shape inside a shape group.
const (
	BoolNone       = -1
	BoolUnion      = 0
	BoolSubtract   = 1
	BoolIntersect  = 2
	BoolDifference = 3
)

// Text behaviours.
const (
	TextAutoWidth  = 0
	TextAutoHeight = 1
	TextFixed      = 2
)

// Layer is any layer, and also a page: every _class shares this
// struct, leaving the fields it does not use empty.
type Layer struct {
	Class               string          `json:"_class"`
	ObjectID            string          `json:"do_objectID"`
	Name                string          `json:"name"`
	IsVisible           *bool           `json:"isVisible"`
	IsLocked            bool            `json:"isLocked"`
	Frame               *Rect           `json:"frame"`
	Rotation            float64         `json:"rotation"` // degrees, counterclockwise
	IsFlippedHorizontal bool            `json:"isFlippedHorizontal"`
	IsFlippedVertical   bool            `json:"isFlippedVertical"`
	ResizingConstraint  *int            `json:"resizingConstraint"`
	BooleanOperation    int             `json:"booleanOperation"`
	Style               *Style          `json:"style"`
	SharedStyleID       string          `json:"sharedStyleID"`
	HasClippingMask     bool            `json:"hasClippingMask"`
	Layers              []*Layer        `json:"layers"`
	Flow                json.RawMessage `json:"flow"`

	// Groups with stack layout.
	GroupLayout       *GroupLayout `json:"groupLayout"`
	PaddingSelection  int          `json:"paddingSelection"`
	HorizontalPadding float64      `json:"horizontalPadding"`
	VerticalPadding   float64      `json:"verticalPadding"`
	LeftPadding       float64      `json:"leftPadding"`
	RightPadding      float64      `json:"rightPadding"`
	TopPadding        float64      `json:"topPadding"`
	BottomPadding     float64      `json:"bottomPadding"`

	// Artboards and symbol masters.
	HasBackgroundColor bool   `json:"hasBackgroundColor"`
	BackgroundColor    *Color `json:"backgroundColor"`

	// Shapes.
	Points         []CurvePoint `json:"points"`
	IsClosed       bool         `json:"isClosed"`
	FixedRadius    float64      `json:"fixedRadius"`
	NumberOfPoints int          `json:"numberOfPoints"`
	Radius         float64      `json:"radius"` // stars: inner radius, 0-1

	// Text.
	AttributedString *AttributedString `json:"attributedString"`
	TextBehaviour    int               `json:"textBehaviour"`

	// Bitmaps.
	Image *FileRef `json:"image"`

	// Symbols.
	SymbolID                         string          `json:"symbolID"`
	OverrideValues                   []OverrideValue `json:"overrideValues"`
	IncludeBackgroundColorInInstance bool            `json:"includeBackgroundColorInInstance"`
}

// Visible reports whether the layer is shown; isVisible defaults to true.
func (l *Layer) Visible() bool { return l.IsVisible == nil || *l.IsVisible }
