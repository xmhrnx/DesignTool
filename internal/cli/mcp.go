package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"

	"github.com/xmhrnx/giode/v2/services/mcp"

	"designtool/internal/activity"
	"designtool/internal/agent"
	"designtool/internal/editor"
	"designtool/internal/fileio"
	"designtool/internal/ingest"
	"designtool/internal/model"
	"designtool/internal/raster/text"
)

// runMCP serves the design tools without a window, over stdio or HTTP.
func runMCP(args []string) error {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	stdio := fs.Bool("stdio", false, "serve on stdin/stdout (for clients that launch the server)")
	addr := fs.String("addr", "127.0.0.1:7601", "HTTP listen address")
	if err := fs.Parse(args); err != nil {
		return err
	}
	ed := editor.New(model.NewDocument("Untitled"))
	ed.Measurer = text.Measurer{}
	if path := fs.Arg(0); path != "" {
		if err := openInto(ed, path); err != nil {
			return err
		}
	}
	var mu sync.Mutex
	rec := activity.Attach(ed)
	host := &agent.Host{
		Feed:   rec.Feed,
		Editor: ed,
		Run: func(_ context.Context, fn func()) error {
			mu.Lock()
			defer mu.Unlock()
			fn()
			return nil
		},
		Save: func(path string) error { return save(ed, path) },
		Open: func(path string) error { return openInto(ed, path) },
	}
	srv := mcp.NewServer("designtool", "1.0")
	srv.Instructions = instructions
	for _, t := range agent.Tools(host) {
		srv.AddTool(t)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *stdio {
		return srv.ServeStdio(ctx, os.Stdin, os.Stdout)
	}
	return srv.ListenAndServe(ctx, *addr, func(a string) {
		fmt.Fprintf(os.Stderr, "designtool MCP server on http://%s/mcp\n", a)
	})
}

// instructions tell agents how to start.
const instructions = Instructions

// Instructions tell agents how to start and how to work with the team.
const Instructions = `Design Tool: build and edit UI designs as a member of the team. ` +
	`Start with set_agent_name (once), document_info and spec_reference. ` +
	`Use build to create whole screens in one call, get_tree to read them back, update/patch_node to edit, ` +
	`render_png to look at the result, export_code for HTML/React/Giode/SVG, and save to write the .dtool file. ` +
	`People ask for work in comments: list_comments, then do the work, reply_comment with what you did and resolve_comment. ` +
	`To keep working as a teammate, loop on wait_for_activity (mentionsMe:true to only handle requests addressed to you or @ai).`

// openInto loads a file into the editor.
func openInto(ed *editor.Editor, path string) error {
	r, err := ingest.Open(path)
	if err != nil {
		return err
	}
	p := ""
	if r.Native {
		p = path
	}
	ed.Replace(r.Doc, p)
	return nil
}

// save writes the document to path, or to where it came from.
func save(ed *editor.Editor, path string) error {
	if path == "" {
		path = ed.Path
	}
	if path == "" {
		return fmt.Errorf("give a path: the document has never been saved")
	}
	if err := fileio.Save(ed.Doc, path); err != nil {
		return err
	}
	ed.Path, ed.Dirty = path, false
	return nil
}
