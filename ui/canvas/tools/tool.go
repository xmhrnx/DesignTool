// Package tools implements the canvas tools: what pressing, dragging
// and releasing the pointer does for each one.
package tools

import (
	"gioui.org/io/pointer"

	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/ui/canvas/viewport"
)

// Kind names a tool.
type Kind string

// Tools.
const (
	Select     Kind = "select"
	FrameTool  Kind = "frame"
	Section    Kind = "section"
	Rect       Kind = "rect"
	Ellipse    Kind = "ellipse"
	Line       Kind = "line"
	Polygon    Kind = "polygon"
	Star       Kind = "star"
	Pen        Kind = "pen"
	Text       Kind = "text"
	Hand       Kind = "hand"
	Eyedropper Kind = "eyedropper"
	Comment    Kind = "comment"
	Sticky     Kind = "sticky"
	Connector  Kind = "connector"
	Vector     Kind = "vector" // editing a vector's points
)

// Pointer is one pointer event as tools see it.
type Pointer struct {
	Screen geom.Vec // pixels in the canvas
	Doc    geom.Vec // document units
	Shift  bool
	Alt    bool
	Mod    bool // Ctrl, or Command on macOS
	Clicks int  // 2 on a double click
}

// Env is what tools use from the canvas.
type Env interface {
	Editor() *editor.Editor
	Viewport() *viewport.Viewport
	SetTool(Kind)
	EditText(n *model.Node)
	Scope() *model.Node
	SetScope(n *model.Node)
	Feedback() *Feedback
	NewComment(at geom.Vec, anchor *model.Node)
	EditPath() bool
	Background() model.Color
	ColorPicked(c model.Color, applied bool, err error)
}

// Tool handles the pointer for one tool.
type Tool interface {
	Press(p Pointer)
	Drag(p Pointer)
	Release(p Pointer)
	Move(p Pointer)
	Cancel()
	Cursor(p Pointer) pointer.Cursor
}

// AnchorMark is a path point to draw, with its handles, in page
// coordinates.
type AnchorMark struct {
	At, In, Out   geom.Vec
	HasIn, HasOut bool
	Selected      bool
}

// Guide is a snapping line to draw, in document units.
type Guide struct {
	Vertical bool
	At       float64
	From, To float64
}

// Feedback is what tools ask the canvas to draw over the design.
type Feedback struct {
	Hover     *model.Node
	Marquee   *geom.Rect
	Guides    []Guide
	PenPath   geom.Path    // the path being drawn or edited, page coordinates
	Anchors   []AnchorMark // its points and handles
	DropInto  *model.Node
	Insert    *[2]geom.Vec // auto layout insertion line
	Measuring bool
}

// New returns a fresh tool of kind k.
func New(k Kind, env Env) Tool {
	switch k {
	case FrameTool, Section, Rect, Ellipse, Line, Polygon, Star:
		return &shapeTool{env: env, kind: k}
	case Text:
		return &textTool{env: env}
	case Pen:
		return &penTool{env: env}
	case Eyedropper:
		return &eyedropper{env: env}
	case Hand:
		return &handTool{env: env}
	case Comment:
		return &commentTool{env: env}
	case Sticky:
		return &stickyTool{env: env}
	case Connector:
		return &connectorTool{env: env}
	}
	return newSelectTool(env)
}

// nodeType maps a drawing tool to the layer kind it makes.
func nodeType(k Kind) model.NodeType {
	return map[Kind]model.NodeType{
		FrameTool: model.TypeFrame, Section: model.TypeSection, Rect: model.TypeRectangle,
		Ellipse: model.TypeEllipse, Line: model.TypeLine, Polygon: model.TypePolygon, Star: model.TypeStar,
	}[k]
}
