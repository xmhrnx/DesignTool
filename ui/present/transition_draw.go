package present

import (
	"image"
	"image/color"

	"designtool/internal/model"

	"github.com/xmhrnx/giode/v2"
)

// scrim dims the frame under an overlay.
var scrim = color.NRGBA{A: 0x99}

// ease is an ease-out curve.
func ease(t float64) float64 { return 1 - (1-t)*(1-t)*(1-t) }

// drawTransition paints the move from one frame to the next at t (0-1).
func (p *Player) drawTransition(gtx giode.Context, from, to *model.Node, kind model.TransitionKind, t float64, size image.Point) {
	box := p.viewport
	fromBox := fit(from, size, float64(gtx.Metric.PxPerDp))
	w := float64(size.X)
	switch kind {
	case model.TransitionSlideIn:
		p.draw(gtx, from, fromBox, 1, 0)
		p.draw(gtx, to, box, 1, (1-t)*w)
	case model.TransitionPush:
		p.draw(gtx, from, fromBox, 1, -t*w)
		p.draw(gtx, to, box, 1, (1-t)*w)
	case model.TransitionInstant:
		p.draw(gtx, to, box, 1, 0)
	default: // dissolve, smart animate
		p.draw(gtx, from, fromBox, float32(1-t), 0)
		p.draw(gtx, to, box, float32(t), 0)
	}
}
