package overlay

import (
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"designtool/internal/model"
)

// remoteSelections outlines what others have selected (people) or just
// edited (agents), in their color, with their name.
func remoteSelections(c *Context) {
	for _, p := range c.People.List {
		if p.ID == c.People.Me || p.Page != c.Editor.PageID || len(p.Selection) == 0 {
			continue
		}
		if p.Kind == model.AuthorAgent && time.Since(p.EditedAt) > AgentMarkTime {
			continue
		}
		col := parseHex(p.Color)
		labelled := false
		for _, id := range p.Selection {
			n := c.Editor.Doc.Node(id)
			if n == nil || n.Hidden {
				continue
			}
			c.outline(n, 1.5*c.Px, col)
			if !labelled {
				labelled = true
				name := p.Name
				if p.Kind == model.AuthorAgent && p.Action != "" {
					name += " · " + p.Action
				}
				tag(c, c.toScreen(n.WorldBounds().Min()).Sub(f32.Pt(0, 18*c.Px)), name, parseHex(p.Color))
			}
		}
	}
}

// AgentMarkTime is how long an agent's last edit stays outlined.
const AgentMarkTime = 10 * time.Second

// remoteCursors draws the other people's pointers.
func remoteCursors(c *Context) {
	for _, p := range c.People.List {
		if p.ID == c.People.Me || p.Cursor == nil || p.Page != c.Editor.PageID {
			continue
		}
		at := c.toScreen(*p.Cursor)
		col := parseHex(p.Color)
		arrow(c, at, col)
		tag(c, at.Add(f32.Pt(12*c.Px, 14*c.Px)), p.Name, col)
	}
}

// arrow draws a pointer shape with its tip at p.
func arrow(c *Context, p f32.Point, col color.NRGBA) {
	s := c.Px
	pts := []f32.Point{f32.Pt(0, 0), f32.Pt(0, 16), f32.Pt(4.5, 12), f32.Pt(8, 19), f32.Pt(10.5, 18), f32.Pt(7, 11), f32.Pt(12.5, 11)}
	var path clip.Path
	path.Begin(c.Ops)
	for i, q := range pts {
		v := p.Add(q.Mul(s))
		if i == 0 {
			path.MoveTo(v)
		} else {
			path.LineTo(v)
		}
	}
	path.Close()
	spec := path.End()
	st := clip.Outline{Path: spec}.Op().Push(c.Ops)
	paint.ColorOp{Color: col}.Add(c.Ops)
	paint.PaintOp{}.Add(c.Ops)
	st.Pop()
}

// tag draws a name label on a colored chip.
func tag(c *Context, p f32.Point, text string, col color.NRGBA) {
	size := 10.5 * c.Px
	w := estimate(text, size)
	rect(c.Ops, p.X, p.Y, p.X+w+10*c.Px, p.Y+size+6*c.Px, col)
	c.Text.Label(c.Ops, text, f32.Pt(p.X+5*c.Px, p.Y+2*c.Px), size, paint.ColorOp{Color: white}, 600)
}
