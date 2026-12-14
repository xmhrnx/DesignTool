package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"time"

	"designtool/internal/activity"
	"designtool/internal/collab"
	"designtool/internal/editor"
	"designtool/internal/ingest"
	"designtool/internal/model"
	"designtool/internal/raster/text"
)

// runServe hosts a document for remote people and agents, headless.
func runServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "0.0.0.0:7700", "listen address")
	token := fs.String("token", os.Getenv("DESIGNTOOL_TOKEN"), "session token (default: a random one, printed)")
	cert := fs.String("tls-cert", "", "TLS certificate file (serve HTTPS)")
	key := fs.String("tls-key", "", "TLS key file")
	every := fs.Duration("save-every", 30*time.Second, "how often unsaved changes are written to the file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("serve needs a .dtool file (created if missing)")
	}
	if *every <= 0 {
		return fmt.Errorf("-save-every must be positive")
	}
	if (*cert == "") != (*key == "") {
		return fmt.Errorf("provide both -tls-cert and -tls-key to serve HTTPS")
	}
	path := fs.Arg(0)
	ed, err := sharedEditor(path)
	if err != nil {
		return err
	}
	if *token == "" {
		*token = collab.NewToken()
	}
	var mu sync.Mutex
	run := func(_ context.Context, fn func()) error {
		mu.Lock()
		defer mu.Unlock()
		fn()
		return nil
	}
	rec := activity.Attach(ed)
	srv := collab.NewServer(ed, rec, collab.Options{Addr: *addr, Token: *token, TLSCert: *cert, TLSKey: *key, Run: run,
		Save: func(p string) error { return save(ed, p) }, Open: func(p string) error { return openInto(ed, p) }})
	if err := srv.Start(); err != nil {
		return err
	}
	scheme := "http"
	if srv.TLS() {
		scheme = "https"
	}
	fmt.Fprintf(os.Stderr, `Design Tool session for %s
  people:  Share ▸ Join a session, address %s://%s  token %s
  agents:  MCP at %s://%s/mcp?name=YourAgent  with header "Authorization: Bearer %s"
`, path, scheme, srv.Addr(), *token, scheme, srv.Addr(), *token)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	tick := time.NewTicker(*every)
	defer tick.Stop()
	flush := func() error {
		mu.Lock()
		defer mu.Unlock()
		if !ed.Dirty {
			return nil
		}
		return save(ed, "")
	}
	for {
		select {
		case <-ctx.Done():
			// Finish outstanding requests before saving the last changes.
			srv.Close()
			return flush()
		case <-tick.C:
			if err := flush(); err != nil {
				fmt.Fprintln(os.Stderr, "save:", err)
			}
		}
	}
}

// sharedEditor only autosaves native documents. A file imported from
// another format must not be overwritten by a .dtool autosave.
func sharedEditor(path string) (*editor.Editor, error) {
	r, err := ingest.Open(path)
	var doc *model.Document
	switch {
	case errors.Is(err, os.ErrNotExist):
		doc = model.NewDocument("Shared design")
	case err != nil:
		return nil, fmt.Errorf("open shared design: %w", err)
	case !r.Native:
		return nil, fmt.Errorf("save %q as a .dtool file before sharing", path)
	default:
		doc = r.Doc
	}
	ed := editor.New(doc)
	ed.Path = path
	ed.Measurer = text.Measurer{}
	return ed, nil
}
