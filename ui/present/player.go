// Package present plays prototypes: a frame fills the window and clicks,
// hovers and timers follow the interactions set in the Flow tab.
package present

import (
	"time"

	"github.com/xmhrnx/giode"

	"designtool/internal/model"
	"designtool/ui/canvas/render"
	"designtool/ui/session"
)

// Player shows one frame at a time and follows interactions.
type Player struct {
	s        *session.Session
	scene    *render.Scene
	current  string   // frame shown
	overlay  string   // frame shown over it, if any
	history  []string // frames to go back to
	anim     *transition
	timer    *pendingTimer
	hovered  string
	onExit   func()
	toolbar  *toolbar
	viewport frameBox
}

// transition animates a change of frame.
type transition struct {
	from     string
	kind     model.TransitionKind
	start    time.Time
	duration time.Duration
}

// pendingTimer is an "after delay" interaction waiting to fire.
type pendingTimer struct {
	frame string
	at    time.Time
	act   model.Interaction
}

// New returns a player; onExit runs when the user leaves it.
func New(s *session.Session, scene *render.Scene, onExit func()) *Player {
	p := &Player{s: s, scene: scene, onExit: onExit}
	p.toolbar = newToolbar(p)
	return p
}

// Start plays from a frame: the one given, else the page's first flow
// start, else the selected or first top-level frame.
func (p *Player) Start(frameID string) bool {
	if frameID == "" {
		frameID = startFrame(p.s)
	}
	if frameID == "" {
		return false
	}
	p.current, p.overlay, p.history, p.anim, p.timer = frameID, "", nil, nil, nil
	p.arm()
	return true
}

// Exit leaves the player.
func (p *Player) Exit() {
	p.timer = nil
	if p.onExit != nil {
		p.onExit()
	}
}

// Layout draws the player.
func (p *Player) Layout(gtx giode.Context) giode.Dimensions {
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Background: "#1b1b1f"},
		p.toolbar,
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, giode.Raw(p.layoutStage)),
	).Layout(gtx)
}

func (p *Player) frame(id string) *model.Node { return p.s.Editor.Node(id) }
