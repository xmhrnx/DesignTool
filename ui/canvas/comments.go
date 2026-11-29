package canvas

import (
	"math"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Comments is the canvas's comment state, shared with the comments
// panel.
type Comments struct {
	Show   bool   // pins are drawn
	Active string // the open thread
	Draft  *Draft // a pin being placed, waiting for its text
	// OnOpen is called when a pin is clicked or a draft is placed.
	OnOpen func()
}

// Draft is where a new comment will go.
type Draft struct {
	At     geom.Vec // page coordinates
	NodeID string   // layer it's pinned to
}

// pinRadius is a pin's radius in dp.
const pinRadius = 13

// Comments returns the comment state.
func (c *Canvas) Comments() *Comments { return &c.comments }

// NewComment starts a comment at a page point.
func (c *Canvas) NewComment(at geom.Vec, anchor *model.Node) {
	d := &Draft{At: at}
	if anchor != nil {
		d.NodeID = anchor.ID
	}
	c.comments.Draft, c.comments.Active, c.comments.Show = d, "", true
	if c.comments.OnOpen != nil {
		c.comments.OnOpen()
	}
}

// OpenThread selects a thread and frames its pin.
func (c *Canvas) OpenThread(id string) {
	t := c.ed.Doc.Thread(id)
	if t == nil {
		return
	}
	c.comments.Active, c.comments.Draft, c.comments.Show = id, nil, true
	if t.PageID != c.ed.PageID {
		c.ed.SetPage(t.PageID)
	}
	at := c.ed.CommentPosition(t)
	c.later(func() {
		if !c.vp.Visible().Inset(-40 / c.vp.Scale()).Contains(at) {
			c.vp.Pan = c.center().Sub(at.Mul(c.vp.Scale()))
		}
	})
}

// pinAt returns the thread whose pin is under screen point s.
func (c *Canvas) pinAt(s geom.Vec) string {
	if !c.comments.Show {
		return ""
	}
	r := pinRadius * c.vp.PxPerDp
	best, dist := "", math.MaxFloat64
	for _, t := range c.ed.Doc.Comments {
		if t.PageID != c.ed.PageID || t.Resolved && t.ID != c.comments.Active {
			continue
		}
		p := c.vp.ToScreen(c.ed.CommentPosition(t))
		// The pin's bubble sits up and right of its point.
		center := p.Add(geom.Vec{X: r, Y: -r})
		if d := center.Dist(s); d <= r+2 && d < dist {
			best, dist = t.ID, d
		}
	}
	return best
}
