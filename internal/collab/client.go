package collab

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"designtool/internal/activity"
	"designtool/internal/editor"
	"designtool/internal/fileio"
	"designtool/internal/team"
)

// Status is a client's connection state.
type Status string

// Connection states.
const (
	Connecting   Status = "connecting"
	Connected    Status = "connected"
	Reconnecting Status = "reconnecting"
	Disconnected Status = "disconnected"
)

// ClientOptions configure joining a session.
type ClientOptions struct {
	URL   string // "http://host:7700" or "https://..."
	Token string
	Name  string
	// Post runs fn on the editor's goroutine.
	Post func(fn func())
	// OnStatus is told about connection changes (any goroutine).
	OnStatus func(Status, error)
	// Team receives the participants; nil makes a new list.
	Team *team.Registry
}

// Client is this app joined to someone else's session.
type Client struct {
	opts       ClientOptions
	base       *url.URL
	ed         *editor.Editor
	rec        *activity.Recorder
	Team       *team.Registry
	seq        atomic.Uint64
	http       *http.Client
	stream     *http.Client
	queue      chan editor.Change
	ctx        context.Context
	cancel     context.CancelFunc
	unregister func()
	mu         sync.Mutex // identity and presence
	me         team.Participant
	pres       team.Participant
	dirty      bool
	joined     bool
	started    bool
}

// NewClient prepares a client for ed; Join connects it.
func NewClient(ed *editor.Editor, rec *activity.Recorder, opts ClientOptions) (*Client, error) {
	raw := strings.TrimRight(strings.TrimSpace(opts.URL), "/")
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("session address %q: want host:port or a URL", opts.URL)
	}
	ctx, cancel := context.WithCancel(context.Background())
	reg := opts.Team
	if reg == nil {
		reg = team.NewRegistry()
	}
	c := &Client{opts: opts, base: u, ed: ed, rec: rec, Team: reg,
		http: &http.Client{Timeout: 60 * time.Second}, stream: &http.Client{},
		queue: make(chan editor.Change, 1024), ctx: ctx, cancel: cancel}
	c.unregister = ed.OnCommit(c.send)
	return c, nil
}

// Me is this client's participant.
func (c *Client) Me() team.Participant {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.me.Clone()
}

// MCPURL is where agents of this session connect.
func (c *Client) MCPURL() string { return c.base.String() + "/mcp" }

func (c *Client) status(s Status, err error) {
	if c.opts.OnStatus != nil {
		c.opts.OnStatus(s, err)
	}
}

// Join connects, loads the shared document into the editor and starts
// following the session.
func (c *Client) Join() error {
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()
		return fmt.Errorf("session client already started")
	}
	c.started = true
	c.mu.Unlock()
	c.status(Connecting, nil)
	if err := c.load(); err != nil {
		c.unregister()
		c.cancel()
		c.status(Disconnected, err)
		return err
	}
	go c.follow()
	go c.sender()
	go c.presenceLoop()
	return nil
}

// load fetches the document and swaps it in.
func (c *Client) load() error {
	if c.opts.Post == nil {
		return fmt.Errorf("join session: missing editor dispatcher")
	}
	var resp joinResponse
	ctx, cancel := context.WithTimeout(c.ctx, 30*time.Second)
	defer cancel()
	if err := c.request(ctx, http.MethodPost, "/v1/join", joinRequest{Name: c.opts.Name}, &resp); err != nil {
		return fmt.Errorf("join session: %w", err)
	}
	doc, err := fileio.Decode(resp.Document)
	if err != nil {
		return err
	}
	if len(resp.Participant.ID) < 4 {
		return fmt.Errorf("join session: invalid participant ID")
	}
	done := make(chan struct{})
	c.opts.Post(func() {
		defer close(done)
		c.mu.Lock()
		if c.ctx.Err() != nil {
			c.mu.Unlock()
			return
		}
		c.me = resp.Participant
		c.pres = c.me
		c.dirty = false
		c.joined = true
		c.mu.Unlock()
		c.seq.Store(resp.Seq)
		c.ed.Replace(doc, "")
		c.ed.Doc.SetIDTag(resp.Participant.ID[:4])
		c.ed.SetMe(resp.Participant.Author())
	})
	select {
	case <-done:
	case <-c.ctx.Done():
	}
	return c.ctx.Err()
}

// Leave disconnects. The editor keeps the document as a local copy.
func (c *Client) Leave() {
	c.cancel()
	c.unregister()
	c.mu.Lock()
	joined := c.joined
	c.joined = false
	c.mu.Unlock()
	if joined {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = c.request(ctx, http.MethodPost, "/v1/leave", nil, nil)
		cancel()
	}
	c.status(Disconnected, nil)
}
