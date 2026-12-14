package present

import (
	"context"
	"github.com/xmhrnx/giode/v2/system/open"
	"time"

	"designtool/internal/model"
)

// do performs an interaction's action.
func (p *Player) do(in model.Interaction) {
	switch in.Action {
	case model.ActionNavigate:
		p.navigate(in.DestinationID, in.Transition, in.DurationMs, true)
	case model.ActionOverlay:
		if p.frame(in.DestinationID) != nil {
			p.overlay = in.DestinationID
			p.arm()
		}
	case model.ActionClose:
		p.overlay = ""
		p.arm()
	case model.ActionBack:
		if p.overlay != "" {
			p.overlay = ""
		} else if n := len(p.history); n > 0 {
			prev := p.history[n-1]
			p.history = p.history[:n-1]
			p.navigate(prev, in.Transition, in.DurationMs, false)
		}
	case model.ActionURL:
		if in.URL != "" {
			app, url := p.s.App, in.URL
			go func() {
				if err := open.URL(context.Background(), app, url); err != nil {
					app.Post(func() { p.s.Error(err) })
				}
			}()
		}
	}
}

// navigate shows another frame, animating from the current one.
func (p *Player) navigate(id string, kind model.TransitionKind, ms int, remember bool) {
	if p.frame(id) == nil || id == p.current {
		return
	}
	if remember {
		p.history = append(p.history, p.current)
	}
	if ms <= 0 {
		ms = 300
	}
	p.anim = &transition{from: p.current, kind: kind, start: time.Now(), duration: time.Duration(ms) * time.Millisecond}
	p.current, p.overlay = id, ""
	p.arm()
}

// Restart goes back to where the flow started.
func (p *Player) Restart() {
	start := p.current
	if len(p.history) > 0 {
		start = p.history[0]
	}
	p.Start(start)
}

// Back goes to the previous frame, or closes an overlay.
func (p *Player) Back() { p.do(backAction) }
