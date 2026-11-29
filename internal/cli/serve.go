package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"time"

	"designtool/internal/activity"
	"designtool/internal/collab"
	"designtool/internal/editor"
	"designtool/internal/fileio"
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
	path := fs.Arg(0)
	ed := editor.New(model.NewDocument("Shared design"))
	ed.Measurer = text.Measurer{}
	if _, err := os.Stat(path); err == nil {
		if err := openInto(ed, path); err != nil {
			return err
		}
	}
	ed.Path = path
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
	defer srv.Close()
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
	flush := func() {
		_ = run(ctx, func() {
			if ed.Dirty {
				if err := fileio.Save(ed.Doc, path); err != nil {
					fmt.Fprintln(os.Stderr, "save:", err)
					return
				}
				ed.Dirty = false
			}
		})
	}
	for {
		select {
		case <-ctx.Done():
			flush()
			return nil
		case <-tick.C:
			flush()
		}
	}
}
