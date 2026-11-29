package agent

import (
	"context"

	"strings"
	"time"

	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
)

type listCommentsArgs struct {
	Status   string `json:"status,omitempty" enum:"open,resolved,all" description:"open by default"`
	Page     string `json:"page,omitempty" description:"page ID or name; every page when empty"`
	Mentions bool   `json:"mentionsMe,omitempty" description:"only threads that mention you (by name, @all or @ai)"`
	Node     string `json:"node,omitempty" description:"only threads pinned to this layer or inside it"`
}

type commentArgs struct {
	Text string   `json:"text" description:"the comment; @Name mentions a person or agent, @ai every agent, @all everyone"`
	Node string   `json:"node,omitempty" description:"layer to pin the comment to"`
	X    *float64 `json:"x,omitempty" description:"page X; the layer's top right when pinned to one"`
	Y    *float64 `json:"y,omitempty"`
}

type replyArgs struct {
	Thread string `json:"thread"`
	Text   string `json:"text"`
}

type resolveArgs struct {
	Thread   string `json:"thread"`
	Resolved *bool  `json:"resolved,omitempty" description:"false reopens; true by default"`
}

type threadArgs struct {
	Thread string `json:"thread"`
}

// threadView is a thread as agents read it.
type threadView struct {
	ID         string        `json:"id"`
	Page       string        `json:"page"`
	Node       string        `json:"node,omitempty"`
	NodeName   string        `json:"nodeName,omitempty"`
	At         geom.Vec      `json:"pagePosition"`
	Resolved   bool          `json:"resolved"`
	ResolvedBy string        `json:"resolvedBy,omitempty"`
	Messages   []messageView `json:"messages"`
	Waiting    bool          `json:"waitingOnYou,omitempty"`
}

type messageView struct {
	ID     string    `json:"id"`
	Author string    `json:"author"`
	Agent  bool      `json:"agent,omitempty"`
	Text   string    `json:"text"`
	Time   time.Time `json:"time"`
}

func (t *tools) commentTools() {
	addCtx(t, "list_comments", "Lists comment threads (open ones by default) with every message. Comments are how people ask for changes: read them, do the work, reply, resolve.",
		func(ctx context.Context, e *editor.Editor, in listCommentsArgs) (any, error) {
			me := t.author(ctx)
			var out []threadView
			for _, th := range e.Doc.Comments {
				if !keepThread(e, th, in, me) {
					continue
				}
				out = append(out, viewThread(e, th, me))
			}
			if out == nil {
				return "no comments match", nil
			}
			return out, nil
		})
	addCtx(t, "get_comment", "Returns one comment thread with every message.", func(ctx context.Context, e *editor.Editor, in threadArgs) (any, error) {
		th := e.Doc.Thread(in.Thread)
		if th == nil {
			return nil, errNotFound("comment thread", in.Thread)
		}
		return viewThread(e, th, t.author(ctx)), nil
	})
	add(t, "add_comment", "Opens a comment thread, pinned to a layer or a page position; use it to ask people questions or report what you did.",
		func(e *editor.Editor, in commentArgs) (any, error) {
			at := geom.Vec{}
			if in.Node != "" {
				n := e.Node(in.Node)
				if n == nil {
					return nil, errNotFound("layer", in.Node)
				}
				b := n.WorldBounds()
				at = geom.Vec{X: b.X + b.W, Y: b.Y}
			}
			if in.X != nil {
				at.X = *in.X
			}
			if in.Y != nil {
				at.Y = *in.Y
			}
			th, err := e.AddComment(in.Text, in.Node, at)
			if err != nil {
				return nil, err
			}
			return map[string]string{"thread": th.ID}, nil
		})
	add(t, "reply_comment", "Replies to a comment thread (reopens it if resolved).", func(e *editor.Editor, in replyArgs) (any, error) {
		m, err := e.Reply(in.Thread, in.Text)
		if err != nil {
			return nil, err
		}
		return map[string]string{"message": m.ID}, nil
	})
	add(t, "resolve_comment", "Marks a thread resolved once the request is done (resolved:false reopens it).", func(e *editor.Editor, in resolveArgs) (any, error) {
		v := in.Resolved == nil || *in.Resolved
		return "ok", e.ResolveComment(in.Thread, v)
	})
}

// keepThread applies the list filters.
func keepThread(e *editor.Editor, th *model.Thread, in listCommentsArgs, me model.Author) bool {
	switch in.Status {
	case "", "open":
		if th.Resolved {
			return false
		}
	case "resolved":
		if !th.Resolved {
			return false
		}
	}
	if in.Page != "" {
		p, err := pageOf(e, in.Page)
		if err != nil || p.ID != th.PageID {
			return false
		}
	}
	if in.Node != "" {
		n := e.Node(th.NodeID)
		if n == nil || (n.ID != in.Node && !isInside(n, in.Node)) {
			return false
		}
	}
	if in.Mentions {
		for _, m := range th.Messages {
			if m.MentionsReader(me.Name, true) {
				return true
			}
		}
		return false
	}
	return true
}

func isInside(n *model.Node, id string) bool {
	for p := n.Parent(); p != nil; p = p.Parent() {
		if p.ID == id {
			return true
		}
	}
	return false
}

func viewThread(e *editor.Editor, th *model.Thread, me model.Author) threadView {
	v := threadView{ID: th.ID, Page: th.PageID, Node: th.NodeID, At: e.CommentPosition(th), Resolved: th.Resolved}
	if n := e.Node(th.NodeID); n != nil {
		v.NodeName = n.Name
	}
	if th.ResolvedBy != nil {
		v.ResolvedBy = th.ResolvedBy.Name
	}
	for _, m := range th.Messages {
		v.Messages = append(v.Messages, messageView{m.ID, m.Author.Name, m.Author.Kind == model.AuthorAgent, m.Text, m.Time})
	}
	if n := len(th.Messages); n > 0 && !th.Resolved {
		last := th.Messages[n-1]
		v.Waiting = !strings.EqualFold(last.Author.Name, me.Name) && anyMention(th, me)
	}
	return v
}

func anyMention(th *model.Thread, me model.Author) bool {
	for _, m := range th.Messages {
		if m.MentionsReader(me.Name, true) {
			return true
		}
	}
	return false
}
