package right

import (
	"fmt"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/input"
	"github.com/xmhrnx/giode/ui/components/scroll"
	"github.com/xmhrnx/giode/ui/components/segmented"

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
	c.filter = giode.Input.Segmented("Open", "Resolved", "All")
	c.filter.Styles(giode.Styles{Width: -1, FontSize: 11})
	field := theme.Field
	field.Padding = giode.SymmetricInset(8, 6)
	c.draft = giode.Input.Text("Write a comment… @name or @ai to ask an agent", field).Lines(2, 8).SubmitOn(giode.SubmitEnterUnlessShift).Label("New comment")
	c.draft.Submit(func(string) { c.postDraft() })
	c.post = widgets.NewTextButton("Comment", "", true, c.postDraft)
	c.cancel = widgets.NewTextButton("Cancel", "", false, func() { cm.Draft = nil })
	c.reply = giode.Input.Text("Reply…", field).Lines(1, 6).SubmitOn(giode.SubmitEnterUnlessShift).Label("Reply")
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
	c.scroll = giode.Scroll(c.content, giode.Styles{ScrollBar: giode.ScrollBar{AutoHide: true, Width: 6}})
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
	var kids []giode.Element
	if cm.Draft != nil {
		kids = append(kids, c.composer())
	}
	threads := c.visible()
	for _, t := range threads {
		kids = append(kids, c.card(t, t.ID == cm.Active))
	}
	if len(threads) == 0 && cm.Draft == nil {
		kids = append(kids, widgets.Empty("No comments here. Press C and click the canvas to leave one; mention @ai to hand work to a connected agent."))
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 8, Padding: giode.UniformInset(10)}, kids...)
}

// composer is the new-comment box.
func (c *CommentsTab) composer() giode.Element {
	where := "on the canvas"
	if d := c.s.Canvas.Comments().Draft; d != nil {
		if n := c.s.Editor.Node(d.NodeID); n != nil {
			where = "on " + n.Name
		}
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 8, Padding: giode.UniformInset(10), BorderRadius: 8, BorderWidth: 1, BorderColor: "theme.primary"},
		giode.Text("New comment "+where, theme.Strong),
		c.draft,
		giode.Row(giode.Styles{Width: -1, Gap: 6, Justify: giode.JustifyEnd}, c.cancel, c.post))
}

// card is one thread: its first message, and everything when open.
func (c *CommentsTab) card(t *model.Thread, open bool) giode.Element {
	id := t.ID
	if !open {
		return giode.Keyed("thread-card", id, func() *giode.PressableElement {
			return giode.Pressable(func(st giode.PressState) giode.Element {
				th := c.s.Editor.Doc.Thread(id)
				if th == nil || len(th.Messages) == 0 {
					return giode.Box(giode.Styles{})
				}
				bg := "theme.panel"
				if st.Hovered {
					bg = "theme.hover"
				}
				kids := []giode.Element{messageView(th.Messages[0], true)}
				if n := len(th.Messages) - 1; n > 0 {
					kids = append(kids, giode.Box(giode.Styles{Padding: giode.Inset{Left: 32}},
						giode.Text(fmt.Sprintf("%d %s · last by %s", n, plural(n, "reply", "replies"), th.Messages[n].Author.Name), theme.Subtle)))
				}
				return giode.Stack(giode.Styles{Width: -1, Gap: 6, Padding: giode.UniformInset(10), BorderRadius: 8, Background: bg,
					BorderWidth: 1, BorderColor: "theme.divider"}, kids...)
			}).Label("Comment thread").OnClick(func(giode.ClickEvent) { c.s.Canvas.OpenThread(id) })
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
			kids = append(kids, giode.Divider(giode.Styles{Color: "theme.divider"}))
		}
		kids = append(kids, messageView(m, false))
	}
	if t.Resolved && t.ResolvedBy != nil {
		kids = append(kids, giode.Text("Resolved by "+t.ResolvedBy.Name, theme.Subtle))
	}
	kids = append(kids, c.reply, giode.Row(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		c.remove, giode.Box(giode.Styles{FlexGrow: 1, Width: -1}), c.resolve, c.send))
	return giode.Stack(giode.Styles{Width: -1, Gap: 8, Padding: giode.UniformInset(10), BorderRadius: 8, Background: "theme.panel",
		BorderWidth: 1, BorderColor: "theme.primary"}, kids...)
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
	return giode.Stack(giode.Styles{Width: -1, Height: -1},
		giode.Row(giode.Styles{Width: -1, Padding: giode.Inset{Top: 10, Left: 12, Right: 8}, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1, Width: -1}, giode.Text(fmt.Sprintf("Comments · %d open", open), theme.Strong)),
			c.show, c.add),
		giode.Box(giode.Styles{Width: -1, Padding: giode.SymmetricInset(10, 8)}, c.filter),
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, c.scroll),
	).Layout(gtx)
}
