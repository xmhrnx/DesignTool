package agent

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2/services/mcp"

	"designtool/internal/activity"
	"designtool/internal/editor"
)

type nameArgs struct {
	Name string `json:"name" description:"how people will see you, e.g. Claude"`
}

type activityArgs struct {
	Since      uint64 `json:"since,omitempty" description:"the 'next' cursor of your previous call; 0 for the latest events"`
	MentionsMe bool   `json:"mentionsMe,omitempty" description:"only comments that mention you, @ai or @all"`
	Comments   bool   `json:"commentsOnly,omitempty" description:"only comment events (skip edits)"`
	Limit      int    `json:"limit,omitempty"`
}

type waitArgs struct {
	activityArgs
	Timeout int `json:"timeoutSeconds,omitempty" description:"how long to wait, 1-55 seconds (default 50)"`
}

// activityPage is what the activity tools return.
type activityPage struct {
	Events []activity.Event `json:"events"`
	Next   uint64           `json:"next"`
	Hint   string           `json:"hint,omitempty"`
}

func (t *tools) teamTools() {
	addCtx(t, "whoami", "Tells you the name you appear under in comments, the activity feed and the participants list.",
		func(ctx context.Context, _ *editor.Editor, _ struct{}) (any, error) {
			return map[string]string{"name": t.author(ctx).Name, "kind": "agent"}, nil
		})
	t.list = append(t.list, mcp.Func("set_agent_name", "Sets the name you appear under (per MCP session). Pick a short, recognizable name once at the start.",
		func(ctx context.Context, in nameArgs) (any, error) {
			name := strings.TrimSpace(in.Name)
			if name == "" {
				return nil, fmt.Errorf("give a name")
			}
			t.names.put(identityFrom(ctx), name)
			return "you are " + name, nil
		}))
	t.list = append(t.list, mcp.Func("list_participants", "Lists the people and agents in this session, where they are and what they last did.",
		func(context.Context, struct{}) (any, error) {
			if t.h.Team == nil {
				return "not in a shared session: only you and the local user", nil
			}
			return t.h.Team.List(), nil
		}))
	t.list = append(t.list, mcp.Func("get_activity", "Returns recent activity: new comments, replies, resolutions and edits, with who did them. Pass 'next' back as 'since' to get only what's new.",
		func(ctx context.Context, in activityArgs) (any, error) {
			if t.h.Feed == nil {
				return nil, fmt.Errorf("no activity feed here")
			}
			since := in.Since
			if since == 0 {
				since = max(t.h.Feed.Seq(), 50) - 50
			}
			return t.page(ctx, t.h.Feed.Since(since, t.filter(ctx, in), limitOf(in.Limit)), since), nil
		}))
	t.list = append(t.list, mcp.Func("wait_for_activity",
		"Waits until something happens that you should look at, then returns it: work like a teammate by looping "+
			"wait_for_activity → read the comment → do the work → reply_comment / resolve_comment. Times out with no events after the timeout.",
		func(ctx context.Context, in waitArgs) (any, error) {
			if t.h.Feed == nil {
				return nil, fmt.Errorf("no activity feed here")
			}
			since := in.Since
			if since == 0 {
				since = t.h.Feed.Seq()
			}
			wait := time.Duration(in.Timeout) * time.Second
			if wait <= 0 || wait > 55*time.Second {
				wait = 50 * time.Second
			}
			evs := t.h.Feed.Wait(ctx, since, t.filter(ctx, in.activityArgs), limitOf(in.Limit), wait)
			return t.page(ctx, evs, since), nil
		}))
}

func limitOf(n int) int {
	if n <= 0 || n > 200 {
		return 50
	}
	return n
}

// filter keeps what the caller asked for, never its own actions.
func (t *tools) filter(ctx context.Context, in activityArgs) func(activity.Event) bool {
	me := t.author(ctx)
	return func(e activity.Event) bool {
		if strings.EqualFold(e.Actor.Name, me.Name) && e.Actor.Kind == me.Kind {
			return false
		}
		isComment := e.Kind == activity.Comment || e.Kind == activity.Reply
		if in.Comments && !isComment && e.Kind != activity.Resolved && e.Kind != activity.Reopened {
			return false
		}
		if in.MentionsMe {
			return isComment && e.ForReader(me.Name, true)
		}
		return true
	}
}

func (t *tools) page(ctx context.Context, evs []activity.Event, since uint64) activityPage {
	p := activityPage{Events: evs, Next: since}
	if len(evs) > 0 {
		p.Next = evs[len(evs)-1].Seq
	} else if t.h.Feed != nil {
		p.Next = max(since, t.h.Feed.Seq())
	}
	if p.Events == nil {
		p.Events = []activity.Event{}
		p.Hint = "nothing new; call again with since=next"
	}
	return p
}
