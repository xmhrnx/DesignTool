package wire

import (
	"encoding/json"

	"designtool/internal/model"
)

// Node is any node of the document tree: DOCUMENT, CANVAS and every
// layer type share it, leaving unused fields empty.
type Node struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	Visible  *bool   `json:"visible"`
	Locked   bool    `json:"locked"`
	Children []*Node `json:"children"`

	// Canvases.
	BackgroundColor    *model.Color `json:"backgroundColor"`
	FlowStartingPoints []FlowStart  `json:"flowStartingPoints"`

	// Geometry.
	AbsoluteBoundingBox *Rect      `json:"absoluteBoundingBox"`
	RelativeTransform   *Transform `json:"relativeTransform"`
	Size                *Vector    `json:"size"`
	Rotation            float64    `json:"rotation"` // radians, counterclockwise
	FillGeometry        []Path     `json:"fillGeometry"`
	StrokeGeometry      []Path     `json:"strokeGeometry"`
	PointCount          int        `json:"pointCount"`
	BooleanOperation    string     `json:"booleanOperation"`

	// Appearance.
	Opacity              *float64          `json:"opacity"`
	BlendMode            string            `json:"blendMode"`
	ClipsContent         bool              `json:"clipsContent"`
	Fills                []Paint           `json:"fills"`
	Strokes              []Paint           `json:"strokes"`
	StrokeWeight         *float64          `json:"strokeWeight"`
	StrokeAlign          string            `json:"strokeAlign"`
	StrokeCap            string            `json:"strokeCap"`
	StrokeJoin           string            `json:"strokeJoin"`
	StrokeDashes         []float64         `json:"strokeDashes"`
	CornerRadius         float64           `json:"cornerRadius"`
	RectangleCornerRadii []float64         `json:"rectangleCornerRadii"`
	Effects              []Effect          `json:"effects"`
	Styles               map[string]string `json:"styles"` // fill/stroke/text/effect/grid -> style id

	// Text.
	Characters              string     `json:"characters"`
	Style                   *TypeStyle `json:"style"`
	CharacterStyleOverrides []int      `json:"characterStyleOverrides"`

	// Auto layout container.
	LayoutMode            string  `json:"layoutMode"`
	ItemSpacing           float64 `json:"itemSpacing"`
	CounterAxisSpacing    float64 `json:"counterAxisSpacing"`
	PaddingLeft           float64 `json:"paddingLeft"`
	PaddingRight          float64 `json:"paddingRight"`
	PaddingTop            float64 `json:"paddingTop"`
	PaddingBottom         float64 `json:"paddingBottom"`
	PrimaryAxisAlignItems string  `json:"primaryAxisAlignItems"`
	CounterAxisAlignItems string  `json:"counterAxisAlignItems"`
	LayoutWrap            string  `json:"layoutWrap"`
	ItemReverseZIndex     bool    `json:"itemReverseZIndex"`

	// Auto layout child.
	LayoutSizingHorizontal string   `json:"layoutSizingHorizontal"`
	LayoutSizingVertical   string   `json:"layoutSizingVertical"`
	LayoutAlign            string   `json:"layoutAlign"`
	LayoutGrow             float64  `json:"layoutGrow"`
	LayoutPositioning      string   `json:"layoutPositioning"`
	MinWidth               *float64 `json:"minWidth"`
	MaxWidth               *float64 `json:"maxWidth"`
	MinHeight              *float64 `json:"minHeight"`
	MaxHeight              *float64 `json:"maxHeight"`

	Constraints *Constraints `json:"constraints"`
	LayoutGrids []LayoutGrid `json:"layoutGrids"`

	// Components.
	ComponentID                  string               `json:"componentId"`
	ComponentPropertyDefinitions map[string]PropDef   `json:"componentPropertyDefinitions"`
	ComponentProperties          map[string]PropValue `json:"componentProperties"`
	ComponentPropertyReferences  map[string]string    `json:"componentPropertyReferences"`

	// Prototyping.
	Interactions       []Interaction `json:"interactions"`
	TransitionNodeID   string        `json:"transitionNodeID"`
	TransitionDuration float64       `json:"transitionDuration"` // milliseconds

	BoundVariables map[string]json.RawMessage `json:"boundVariables"`
}

// IsVisible reports whether the node is shown (visible defaults to true).
func (n *Node) IsVisible() bool { return n.Visible == nil || *n.Visible }
