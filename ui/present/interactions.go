package present

import (
	"time"

	"gioui.org/io/pointer"
	"gioui.org/op"

	"github.com/xmhrnx/giode/v2"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// handle routes pointer events to interactions.
func (p *Player) handle(gtx giode.Context) {
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: p, Kinds: pointer.Press | pointer.Move | pointer.Leave})
		if !ok {
			return
		}
		e, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		s := geom.Vec{X: float64(e.Position.X), Y: float64(e.Position.Y)}
		switch e.Kind {
		case pointer.Press:
			p.click(s)
		case pointer.Move:
			p.hover(s)
		case pointer.Leave:
			p.hovered = ""
		}
	}
}

// shown returns the frame under the pointer's layer: the overlay when
// one is open.
func (p *Player) shown() (*model.Node, frameBox) {
	if ov := p.frame(p.overlay); ov != nil {
		box := p.viewport
		w, h := ov.W*box.scale, ov.H*box.scale
		box.origin = geom.Vec{X: (box.size.X - w) / 2, Y: (box.size.Y - h) / 2}
		return ov, box
	}
	return p.frame(p.current), p.viewport
}

// target finds the innermost layer at s with an interaction for trigger.
func (p *Player) target(s geom.Vec, trigger model.Trigger) (*model.Node, *model.Interaction) {
	f, box := p.shown()
	if f == nil {
		return nil, nil
	}
	at := p.toFrame(f, box, s)
	var hit *model.Node
	var act *model.Interaction
	model.Walk(f, func(n *model.Node) bool {
		if n.Hidden || !n.WorldBounds().Contains(at) {
			return false
		}
		for i := range n.Interactions {
			if n.Interactions[i].Trigger == trigger {
				hit, act = n, &n.Interactions[i]
			}
		}
		return true
	})
	return hit, act
}

func (p *Player) click(s geom.Vec) {
	if p.overlay != "" {
		if ov, box := p.shown(); ov != nil && !box.contains(ov, s) {
			p.overlay = "" // a click outside an overlay closes it
			return
		}
	}
	if _, act := p.target(s, model.TriggerClick); act != nil {
		p.do(*act)
		return
	}
	if _, act := p.target(s, model.TriggerPress); act != nil {
		p.do(*act)
	}
}

func (p *Player) hover(s geom.Vec) {
	n, act := p.target(s, model.TriggerHover)
	id := ""
	if n != nil {
		id = n.ID
	}
	if id != p.hovered {
		p.hovered = id
		if act != nil {
			p.do(*act)
		}
	}
}

// arm starts the "after delay" interaction of the frame now shown.
func (p *Player) arm() {
	p.timer = nil
	f, _ := p.shown()
	if f == nil {
		return
	}
	model.Walk(f, func(n *model.Node) bool {
		for _, in := range n.Interactions {
			if in.Trigger == model.TriggerAfterDelay && p.timer == nil {
				d := time.Duration(max(in.DelayMs, 1)) * time.Millisecond
				p.timer = &pendingTimer{frame: f.ID, at: time.Now().Add(d), act: in}
			}
		}
		return true
	})
}

// fire runs a due timer, or asks for a frame when it will be.
func (p *Player) fire(gtx giode.Context) {
	t := p.timer
	if t == nil {
		return
	}
	if time.Now().Before(t.at) {
		gtx.Execute(op.InvalidateCmd{At: t.at})
		return
	}
	p.timer = nil
	if f, _ := p.shown(); f != nil && f.ID == t.frame {
		p.do(t.act)
	}
}

// contains reports whether s is on frame n drawn at box.
func (b frameBox) contains(n *model.Node, s geom.Vec) bool {
	return s.X >= b.origin.X && s.Y >= b.origin.Y && s.X <= b.origin.X+n.W*b.scale && s.Y <= b.origin.Y+n.H*b.scale
}
