package overlay

import (
	"image/color"
	"strconv"

	"gioui.org/f32"
	"gioui.org/op/paint"

	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/team"
)

// commentPins draws a speech-bubble pin for every comment thread on the
// page (resolved ones only while open), and the draft pin.
func commentPins(c *Context) {
	if !c.ShowComments {
		return
	}
	page := c.Editor.PageID
	for _, t := range c.Editor.Doc.Comments {
		if t.PageID != page || len(t.Messages) == 0 || (t.Resolved && t.ID != c.ActiveThread) {
			continue
		}
		first := t.Messages[0].Author
		col := parseHex(team.ColorFor(first.Name))
		if t.Resolved {
			col = color.NRGBA{R: 0x9a, G: 0x9a, B: 0xa5, A: 0xff}
		}
		label := initial(first.Name)
		if first.Kind == model.AuthorAgent {
			label = "AI"
		}
		pin(c, c.CommentAt(t), col, label, t.ID == c.ActiveThread, len(t.Messages)-1)
	}
	if c.Draft != nil {
		pin(c, *c.Draft, accent, "+", true, 0)
	}
}

// pin draws one bubble whose bottom-left corner points at p.
func pin(c *Context, p geom.Vec, col color.NRGBA, label string, active bool, replies int) {
	r := 13 * c.Px
	at := c.toScreen(p)
	center := at.Add(f32.Pt(r, -r))
	if active {
		circle(c.Ops, center, r+3*c.Px, withAlpha(accent, 0x70))
	}
	circle(c.Ops, center, r+2*c.Px, white)
	rect(c.Ops, at.X, at.Y-r-2*c.Px, at.X+r+2*c.Px, at.Y, white)
	circle(c.Ops, center, r, col)
	rect(c.Ops, at.X+2*c.Px, at.Y-r, at.X+r, at.Y-2*c.Px, col)
	size := 11 * c.Px
	w := estimate(label, size)
	c.Text.Label(c.Ops, label, f32.Pt(center.X-w/2, center.Y-size*0.62), size, paint.ColorOp{Color: white}, 700)
	if replies > 0 {
		b := center.Add(f32.Pt(r*0.85, -r*0.85))
		circle(c.Ops, b, 7*c.Px, white)
		circle(c.Ops, b, 6*c.Px, color.NRGBA{R: 0x1c, G: 0x1c, B: 0x22, A: 0xff})
		n := strconv.Itoa(min(replies, 9))
		bs := 8.5 * c.Px
		c.Text.Label(c.Ops, n, f32.Pt(b.X-estimate(n, bs)/2, b.Y-bs*0.62), bs, paint.ColorOp{Color: white}, 700)
	}
}

func initial(name string) string {
	for _, r := range name {
		return string(r)
	}
	return "?"
}

// parseHex reads "#rrggbb".
func parseHex(s string) color.NRGBA {
	c, err := model.ParseColor(s)
	if err != nil {
		return accent
	}
	r, g, b, a := c.Bytes()
	return color.NRGBA{R: r, G: g, B: b, A: a}
}
