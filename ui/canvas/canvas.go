// Package canvas is the infinite design canvas: it draws the current
// page through the cached scene renderer, routes the pointer to the
// active tool, pans and zooms, and hosts inline text editing.
package canvas

import (
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"image"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/elements"

	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/team"
	"designtool/ui/canvas/overlay"
	"designtool/ui/canvas/render"
	"designtool/ui/canvas/tools"
	"designtool/ui/canvas/viewport"
	"designtool/ui/theme"
)

// Canvas is the design canvas element. Create it once.
type Canvas struct {
	ed       *editor.Editor
	vp       *viewport.Viewport
	scene    *render.Scene
	kind     tools.Kind
	tool     tools.Tool
	feedback tools.Feedback
	scope    *model.Node
	text     *textEditor
	onTool   func(tools.Kind)

	placed    bool
	pageShown string
	views     map[string]viewState // per page camera
	pan       panState
	click     clickState
	cursor    pointer.Cursor
	space     bool
	rulers    bool
	grids     bool
	stats     Stats
	pending   []func()
	origin    image.Point // canvas position in the window, pixels
	onMenu    func(window f32.Point)
	comments  Comments
	guide     guideDrag
	mini      minimap
	people    func() ([]team.Participant, string)
	onPointer func(at *geom.Vec)
}

// viewState remembers where a page was looked at.
type viewState struct {
	zoom float64
	pan  geom.Vec
}

// panState tracks a middle-button or space drag.
type panState struct {
	active bool
	last   geom.Vec
}

// clickState counts presses for double clicks.
type clickState struct {
	at    time.Time
	pos   geom.Vec
	count int
}

// Stats are numbers for the status bar.
type Stats struct {
	Drawn     int
	FrameTime time.Duration
}

// New returns a canvas editing ed.
func New(ed *editor.Editor) *Canvas {
	c := &Canvas{ed: ed, vp: viewport.New(), scene: render.NewScene(), kind: tools.Select,
		views: map[string]viewState{}, rulers: false, grids: true, comments: Comments{Show: true}}
	c.tool = tools.New(tools.Select, c)
	c.text = newTextEditor(c)
	ed.Measurer = c.scene.Text
	return c
}

// OnToolChange registers fn to run when the tool changes.
func (c *Canvas) OnToolChange(fn func(tools.Kind)) { c.onTool = fn }

// Tool returns the active tool.
func (c *Canvas) Tool() tools.Kind { return c.kind }

// SetTool switches tools.
func (c *Canvas) SetTool(k tools.Kind) {
	if k == c.kind {
		return
	}
	c.tool.Cancel()
	c.kind = k
	c.tool = tools.New(k, c)
	c.feedback = tools.Feedback{}
	if c.onTool != nil {
		c.onTool(k)
	}
}

// Stats returns rendering numbers of the last frame.
func (c *Canvas) Stats() Stats { return c.stats }

// SetSpace tells the canvas whether the space bar is held (pan mode).
func (c *Canvas) SetSpace(down bool) { c.space = down }

// ToggleRulers shows or hides the rulers.
func (c *Canvas) ToggleRulers() { c.rulers = !c.rulers }

// ToggleGrids shows or hides frames' layout grids.
func (c *Canvas) ToggleGrids() { c.grids = !c.grids }

// Rulers reports whether rulers show.
func (c *Canvas) Rulers() bool { return c.rulers }

// Grids reports whether layout grids show.
func (c *Canvas) Grids() bool { return c.grids }

// Layout draws the canvas and handles its input.
func (c *Canvas) Layout(gtx giode.Context) giode.Dimensions {
	start := time.Now()
	size := gtx.Constraints.Max
	c.vp.Size = geom.Vec{X: float64(size.X), Y: float64(size.Y)}
	c.vp.PxPerDp = float64(gtx.Metric.PxPerDp)
	c.switchPage()
	if !c.placed && size.X > 0 {
		c.placed = true
		c.fitContent()
	}
	for _, fn := range c.pending {
		fn()
	}
	c.pending = nil
	elements.TrackPosition(&c.origin)
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	defer area.Pop()
	c.handlePointer(gtx)

	page := c.ed.Page()
	bg := page.Background
	if theme.Dark() && bg == model.DefaultCanvas {
		bg = darkCanvas
	}
	paint.ColorOp{Color: toNRGBA(bg)}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	c.scene.Density = c.vp.PxPerDp
	drawn, again := c.scene.Draw(gtx.Ops, c.ed.Doc, page, c.vp.Transform(), c.vp.Visible(), c.text.editing)
	c.stats.Drawn = drawn
	if !again.IsZero() {
		gtx.Execute(op.InvalidateCmd{At: again})
	}
	overlay.Draw(&overlay.Context{
		Ops: gtx.Ops, Editor: c.ed, View: c.vp, Feedback: &c.feedback, Text: c.scene.Text,
		Scope: c.scope, Editing: c.text.editing, Dark: theme.Dark(), Px: gtx.Metric.PxPerDp,
		Rulers: c.rulers, Grids: c.grids,
		ShowComments: c.comments.Show, ActiveThread: c.comments.Active, Draft: c.draftPoint(),
		CommentAt: c.ed.CommentPosition, People: c.participants(),
	})
	c.drawMinimap(gtx)
	c.scheduleMarkExpiry(gtx)
	event.Op(gtx.Ops, c)
	c.cursor.Add(gtx.Ops)
	c.text.layout(gtx)
	c.stats.FrameTime = time.Since(start)
	return giode.Dimensions{Size: size}
}

// switchPage saves and restores the camera per page.
func (c *Canvas) switchPage() {
	id := c.ed.PageID
	if id == c.pageShown {
		return
	}
	if c.pageShown != "" {
		c.views[c.pageShown] = viewState{c.vp.Zoom, c.vp.Pan}
	}
	c.pageShown = id
	c.scope = nil
	c.feedback = tools.Feedback{}
	if v, ok := c.views[id]; ok {
		c.vp.Zoom, c.vp.Pan = v.zoom, v.pan
		return
	}
	if c.placed {
		c.fitContent()
	}
}

func toNRGBA(m model.Color) color.NRGBA {
	r, g, b, a := m.Bytes()
	return color.NRGBA{R: r, G: g, B: b, A: a}
}

// center is the middle of the canvas in pixels.
func (c *Canvas) center() geom.Vec { return c.vp.Size.Mul(0.5) }

// darkCanvas replaces the default page color in dark mode, so the
// canvas doesn't glare; pages with a color of their own keep it.
var darkCanvas = model.MustColor("#1e1e22")

// OnContextMenu registers fn to open a menu at a window position when
// the canvas is right-clicked.
func (c *Canvas) OnContextMenu(fn func(window f32.Point)) { c.onMenu = fn }

// OnPresence registers where to report the pointer (nil when it leaves),
// and where the other participants come from.
func (c *Canvas) OnPresence(pointer func(at *geom.Vec), people func() ([]team.Participant, string)) {
	c.onPointer, c.people = pointer, people
}

// participants lists the others in the session for the overlays.
func (c *Canvas) participants() overlay.People {
	if c.people == nil {
		return overlay.People{}
	}
	list, me := c.people()
	return overlay.People{List: list, Me: me}
}

// draftPoint is where the draft comment pin goes, if any.
func (c *Canvas) draftPoint() *geom.Vec {
	if c.comments.Draft == nil {
		return nil
	}
	at := c.comments.Draft.At
	return &at
}

// scheduleMarkExpiry redraws when an agent's edit outline should fade.
func (c *Canvas) scheduleMarkExpiry(gtx giode.Context) {
	if c.people == nil {
		return
	}
	list, _ := c.people()
	var next time.Time
	for _, p := range list {
		if end := p.EditedAt.Add(overlay.AgentMarkTime); p.Kind == model.AuthorAgent && end.After(time.Now()) && (next.IsZero() || end.Before(next)) {
			next = end
		}
	}
	if !next.IsZero() {
		gtx.Execute(op.InvalidateCmd{At: next})
	}
}
