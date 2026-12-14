package right

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"designtool/internal/model"
	"designtool/ui/session"
	"designtool/ui/theme"
	"designtool/ui/widgets"
)

// CommentsTab lists comment threads, opens one to read and reply, and
// writes new comments placed with the comment tool.
type CommentsTab struct {
	s       *session.Session
	scroll  *scroll.Scroll
	filter  *segmented.Control
	draft   *input.Input
	post    *widgets.TextButton
	cancel  *widgets.TextButton
	reply   *input.Input
	send    *widgets.TextButton
	resolve *widgets.TextButton
	remove  *widgets.IconButton
	add     *widgets.IconButton
	show    *widgets.IconButton
	replyTo string
}

// NewCommentsTab builds the tab once.
func NewCommentsTab(s *session.Session) *CommentsTab {
	c := &CommentsTab{s: s}
	cm := s.Canvas.Comments()
	c.filter = newThreadFilter()
	field := theme.Field
	field.Padding = giode.SymmetricInset(8, 6)
	c.draft = newDraftField(field)
	c.draft.Submit(func(string) { c.postDraft() })
	c.post = widgets.NewTextButton("Comment", "", true, c.postDraft)
	c.cancel = widgets.NewTextButton("Cancel", "", false, func() { cm.Draft = nil })
	c.reply = newReplyField(field)
	c.reply.Submit(func(string) { c.sendReply() })
	c.send = widgets.NewTextButton("Reply", "", true, c.sendReply)
	c.resolve = widgets.NewTextButton("Resolve", "check", false, func() {
		if t := s.Editor.Doc.Thread(cm.Active); t != nil {
			s.Error(s.Editor.ResolveComment(t.ID, !t.Resolved))
		}
	})
	c.remove = widgets.NewIconButton("trash", "Delete thread", func() {
		if cm.Active != "" {
			s.Editor.DeleteComment(cm.Active)
			cm.Active = ""
		}
	}).Size(26)
	c.add = widgets.NewIconButton("plus", "New comment  "+giode.FormatShortcut("C"), func() { s.Canvas.SetTool("comment") }).Size(26)
	c.show = widgets.NewIconButton("eye", "Show pins on the canvas", func() { cm.Show = !cm.Show }).Size(26).
		Active(func() bool { return cm.Show })
	c.scroll = newCommentsTabScroll(c)
	return c
}

// FocusDraft puts the cursor in the new comment field.
func (c *CommentsTab) FocusDraft() { c.draft.Focus() }

func (c *CommentsTab) postDraft() {
	cm := c.s.Canvas.Comments()
	d := cm.Draft
	if d == nil || c.draft.Text() == "" {
		return
	}
	t, err := c.s.Editor.AddComment(c.draft.Text(), d.NodeID, d.At)
	if err != nil {
		c.s.Error(err)
		return
	}
	c.draft.SetText("")
	cm.Draft, cm.Active = nil, t.ID
	c.s.Canvas.SetTool("select")
}

func (c *CommentsTab) sendReply() {
	id := c.s.Canvas.Comments().Active
	if id == "" || c.reply.Text() == "" {
		return
	}
	if _, err := c.s.Editor.Reply(id, c.reply.Text()); err != nil {
		c.s.Error(err)
		return
	}
	c.reply.SetText("")
}

// visible lists the threads the filter shows, newest activity first.
func (c *CommentsTab) visible() []*model.Thread {
	var out []*model.Thread
	all := c.s.Editor.Doc.Comments
	for i := len(all) - 1; i >= 0; i-- {
		t := all[i]
		switch c.filter.Selected() {
		case 0:
			if t.Resolved {
				continue
			}
		case 1:
			if !t.Resolved {
				continue
			}
		}
		out = append(out, t)
	}
	return out
}

func (c *CommentsTab) content() giode.Element {
	cm := c.s.Canvas.Comments()
	var cards []giode.Element
	for _, t := range c.visible() {
		cards = append(cards, c.card(t, t.ID == cm.Active))
	}
	return c.contentView(cm.Draft != nil, cards)
}

// composer is the new-comment box.
func (c *CommentsTab) composer() giode.Element {
	where := "on the canvas"
	if d := c.s.Canvas.Comments().Draft; d != nil {
		if n := c.s.Editor.Node(d.NodeID); n != nil {
			where = "on " + n.Name
		}
	}
	return c.composerView(where)
}

// card is one thread: its first message, and everything when open.
func (c *CommentsTab) card(t *model.Thread, open bool) giode.Element {
	id := t.ID
	if !open {
		return giode.Keyed("thread-card", id, func() *giode.PressableElement {
			return threadButton(func(st giode.PressState) giode.Element {
				th := c.s.Editor.Doc.Thread(id)
				if th == nil || len(th.Messages) == 0 {
					return emptyThread()
				}
				bg := "theme.panel"
				if st.Hovered {
					bg = "theme.hover"
				}
				return threadPreview(bg, th.Messages)
			}, func(giode.ClickEvent) { c.s.Canvas.OpenThread(id) })
		})
	}
	if c.replyTo != id {
		c.replyTo = id
		c.reply.SetText("")
	}
	c.resolve.SetLabel(map[bool]string{true: "Reopen", false: "Resolve"}[t.Resolved])
	kids := []giode.Element{}
	for i, m := range t.Messages {
		if i > 0 {
			kids = append(kids, c.messageDivider())
		}
		kids = append(kids, messageView(m, false))
	}
	return c.openThread(t, kids)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// Layout draws the tab.
func (c *CommentsTab) Layout(gtx giode.Context) giode.Dimensions {
	open := 0
	for _, t := range c.s.Editor.Doc.Comments {
		if !t.Resolved {
			open++
		}
	}
	return c.panelView(open).Layout(gtx)
}
