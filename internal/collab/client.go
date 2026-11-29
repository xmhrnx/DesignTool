package collab

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"designtool/internal/activity"
	"designtool/internal/editor"
	"designtool/internal/fileio"
	"designtool/internal/geom"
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
	opts   ClientOptions
	base   *url.URL
	ed     *editor.Editor
	rec    *activity.Recorder
	Team   *team.Registry
	me     team.Participant
	seq    atomic.Uint64
	http   *http.Client
	stream *http.Client
	queue  chan editor.Change
	ctx    context.Context
	cancel context.CancelFunc
	presMu sync.Mutex
	pres   *team.Participant
	presCh chan struct{}
	joined atomic.Bool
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
		queue: make(chan editor.Change, 1024), ctx: ctx, cancel: cancel, presCh: make(chan struct{}, 1)}
	ed.OnCommit(c.send)
	return c, nil
}

// Me is this client's participant.
func (c *Client) Me() team.Participant { return c.me }

// MCPURL is where agents of this session connect.
func (c *Client) MCPURL() string { return c.base.String() + "/mcp" }

func (c *Client) status(s Status, err error) {
	if c.opts.OnStatus != nil {
		c.opts.OnStatus(s, err)
	}
}

// request sends one authorized request.
func (c *Client) request(ctx context.Context, method, path string, body any, out any) error {
	var rd io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base.String()+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.opts.Token)
	req.Header.Set("Content-Type", "application/json")
	if c.me.ID != "" {
		req.Header.Set("X-Participant", c.me.ID)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(string(msg)))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

// Join connects, loads the shared document into the editor and starts
// following the session.
func (c *Client) Join() error {
	c.status(Connecting, nil)
	if err := c.load(); err != nil {
		c.status(Disconnected, err)
		return err
	}
	c.joined.Store(true)
	go c.follow()
	go c.sender()
	go c.presenceLoop()
	return nil
}

// load fetches the document and swaps it in.
func (c *Client) load() error {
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
	c.me = resp.Participant
	c.seq.Store(resp.Seq)
	done := make(chan struct{})
	c.opts.Post(func() {
		c.ed.Replace(doc, "")
		c.ed.Doc.SetIDTag(c.me.ID[:4])
		c.ed.SetMe(c.me.Author())
		close(done)
	})
	select {
	case <-done:
	case <-c.ctx.Done():
		return c.ctx.Err()
	}
	return nil
}

// send queues a local change for the server, in order.
func (c *Client) send(ch editor.Change) {
	if !c.joined.Load() {
		return
	}
	ch.Origin = c.me.ID
	select {
	case c.queue <- ch:
	default:
		c.status(Reconnecting, errors.New("too many unsent changes"))
	}
}

// sender posts queued changes one by one, retrying until they land.
func (c *Client) sender() {
	for {
		select {
		case <-c.ctx.Done():
			return
		case ch := <-c.queue:
			for backoff := 500 * time.Millisecond; ; backoff = min(backoff*2, 10*time.Second) {
				err := c.request(c.ctx, http.MethodPost, "/v1/changes", ch, &changeResponse{})
				if err == nil || c.ctx.Err() != nil {
					break
				}
				c.status(Reconnecting, err)
				select {
				case <-time.After(backoff):
				case <-c.ctx.Done():
					return
				}
			}
		}
	}
}

// follow reads the event stream, reconnecting after errors.
func (c *Client) follow() {
	for backoff := time.Second; c.ctx.Err() == nil; {
		err := c.stream1()
		if c.ctx.Err() != nil {
			return
		}
		if errors.Is(err, errReset) {
			if lerr := c.load(); lerr != nil {
				err = lerr
			} else {
				continue
			}
		}
		c.status(Reconnecting, err)
		select {
		case <-time.After(backoff):
		case <-c.ctx.Done():
			return
		}
		backoff = min(backoff*2, 15*time.Second)
	}
}

var errReset = errors.New("session reset")

// stream1 reads one connection of the event stream.
func (c *Client) stream1() error {
	q := url.Values{"since": {strconv.FormatUint(c.seq.Load(), 10)}, "token": {c.opts.Token}}
	req, err := http.NewRequestWithContext(c.ctx, http.MethodGet, c.base.String()+"/v1/events?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.opts.Token)
	resp, err := c.stream.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("event stream: %s", resp.Status)
	}
	c.status(Connected, nil)
	return readEvents(resp.Body, c.handle)
}

// handle applies one event.
func (c *Client) handle(ev sseEvent) error {
	switch ev.kind {
	case EventChange:
		var ch editor.Change
		if err := json.Unmarshal(ev.data, &ch); err != nil {
			return err
		}
		c.seq.Store(ch.Seq)
		c.opts.Post(func() {
			_ = c.ed.ApplyRemote(ch)
			if ch.Origin != c.me.ID {
				c.rec.Record(ch)
			}
		})
	case EventPresence:
		var p presenceEvent
		if err := json.Unmarshal(ev.data, &p); err != nil {
			return err
		}
		c.Team.Replace(p.Participants)
	case EventReset:
		return errReset
	}
	return nil
}

// SetPresence updates where this participant is; it's sent at most ten
// times a second.
func (c *Client) SetPresence(page string, cursor *geom.Vec, selection []string) {
	c.presMu.Lock()
	p := c.me
	p.Page, p.Cursor, p.Selection = page, cursor, selection
	c.pres = &p
	c.presMu.Unlock()
	select {
	case c.presCh <- struct{}{}:
	default:
	}
}

func (c *Client) presenceLoop() {
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	heartbeat := time.NewTicker(10 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-heartbeat.C:
		case <-tick.C:
			c.presMu.Lock()
			pending := c.pres != nil
			c.presMu.Unlock()
			if !pending {
				continue
			}
		}
		c.presMu.Lock()
		p := c.pres
		c.pres = nil
		c.presMu.Unlock()
		if p == nil {
			cur := c.me
			p = &cur
		}
		if err := c.request(c.ctx, http.MethodPost, "/v1/presence", p, nil); err != nil && strings.Contains(err.Error(), "410") {
			c.status(Reconnecting, err)
		}
	}
}

// Leave disconnects. The editor keeps the document as a local copy.
func (c *Client) Leave() {
	if c.joined.Swap(false) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = c.request(ctx, http.MethodPost, "/v1/leave", nil, nil)
		cancel()
	}
	c.cancel()
	c.status(Disconnected, nil)
}
