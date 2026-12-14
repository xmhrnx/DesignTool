// Package agent exposes the editor to AI agents as MCP tools. The same
// tools run inside the desktop app (on the UI goroutine) and in the
// headless server.
package agent

import (
	"context"
	"fmt"

	"github.com/xmhrnx/giode/v2/services/mcp"

	"designtool/internal/activity"
	"designtool/internal/editor"
	"designtool/internal/team"
)

// Runner runs fn where the editor may be touched: the UI goroutine in
// the app, under a lock in the headless server.
type Runner func(ctx context.Context, fn func()) error

// Host is what the tools need from their environment. View is optional:
// it's nil headless.
type Host struct {
	Editor *editor.Editor
	Run    Runner
	View   View
	// Save writes the document to its path (or the given one).
	Save func(path string) error
	// Open replaces the document with a file.
	Open func(path string) error
	// Feed is the document's activity; Team the people and agents in
	// the session. Either may be nil.
	Feed *activity.Feed
	Team *team.Registry
}

// View is the canvas the tools can steer in the app.
type View interface {
	ZoomToFit()
	ZoomToNodes(ids []string)
	SetZoom(z float64)
}

// tools collects tool definitions in registration order.
type tools struct {
	h     *Host
	list  []mcp.Tool
	names names
}

// Tools returns every design tool bound to h.
func Tools(h *Host) []mcp.Tool {
	t := &tools{h: h}
	t.documentTools()
	t.pageTools()
	t.nodeTools()
	t.structureTools()
	t.componentTools()
	t.variableTools()
	t.styleTools()
	t.kitTools()
	t.historyTools()
	t.versionTools()
	t.boardTools()
	t.viewTools()
	t.ioTools()
	t.commentTools()
	t.teamTools()
	return t.list
}

// add registers a tool whose handler runs on the editor's goroutine,
// with the calling agent as the author of what it changes.
func add[In any](t *tools, name, desc string, fn func(e *editor.Editor, in In) (any, error)) {
	addCtx(t, name, desc, func(_ context.Context, e *editor.Editor, in In) (any, error) { return fn(e, in) })
}

// addCtx is add for tools that need the request context (to know the
// caller, or to wait).
func addCtx[In any](t *tools, name, desc string, fn func(ctx context.Context, e *editor.Editor, in In) (any, error)) {
	t.list = append(t.list, mcp.Func(name, desc, func(ctx context.Context, in In) (any, error) {
		var out any
		var err error
		me := t.author(ctx)
		if runErr := t.h.Run(ctx, func() {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("%s failed: %v", name, r)
				}
			}()
			e := t.h.Editor
			before := e.Changes()
			e.As(me, func() { out, err = fn(ctx, e, in) })
			// Replies may reference live layers, variables or styles. Encode
			// them before releasing the editor to the next request.
			if err == nil {
				switch out.(type) {
				case nil, string, *mcp.Result:
					// The MCP transport handles these directly.
				default:
					out, err = mcp.JSON(out)
				}
			}
			if t.h.Team != nil {
				var nodes []string
				if e.Changes() != before {
					nodes = outermost(e, e.LastChange().NodeIDs())
				}
				t.h.Team.Agent(me.Name, name, nodes, e.PageID)
			}
		}); runErr != nil {
			return nil, runErr
		}
		if err != nil {
			return nil, err
		}
		return out, nil
	}))
}
