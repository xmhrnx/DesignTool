package collab

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/xmhrnx/giode/services/mcp"

	"designtool/internal/activity"
	"designtool/internal/agent"
	"designtool/internal/editor"
	"designtool/internal/team"
)

// keepLog is how many changes the server keeps for clients catching up.
const keepLog = 2000

// Options configure a server.
type Options struct {
	Addr    string // listen address, "0.0.0.0:7700"
	Token   string // required from every client; empty allows anyone
	TLSCert string // serve HTTPS with this certificate and key
	TLSKey  string
	// Host names the person hosting from the app; empty for a headless
	// server.
	Host string
	// Run runs fn where the editor may be used (the UI goroutine in the
	// app); nil uses a mutex.
	Run agent.Runner
	// Save and Open back the agents' save and open tools.
	Save func(path string) error
	Open func(path string) error
	// Team is the participants list to use; nil makes a new one.
	Team *team.Registry
	// OnTeam runs (on any goroutine) when participants change.
	OnTeam func()
}

// Server hosts a document for people and agents to edit together.
type Server struct {
	ed       *editor.Editor
	rec      *activity.Recorder
	Team     *team.Registry
	opts     Options
	run      agent.Runner
	hub      *hub
	names    agentNames
	mu       sync.Mutex // seq, log, queuedFrom
	seq      uint64
	log      []logged
	queued   uint64 // first seq applied while the host had a gesture open
	host     team.Participant
	http     *http.Server
	addr     string
	presence chan struct{}
	stop     chan struct{}
}

// NewServer prepares a server for ed. The host's own commits are
// published through Publish, which the server registers with OnCommit.
func NewServer(ed *editor.Editor, rec *activity.Recorder, opts Options) *Server {
	reg := opts.Team
	if reg == nil {
		reg = team.NewRegistry()
	}
	s := &Server{ed: ed, rec: rec, Team: reg, opts: opts, hub: newHub(),
		presence: make(chan struct{}, 1), stop: make(chan struct{})}
	s.run = opts.Run
	if s.run == nil {
		var mu sync.Mutex
		s.run = func(_ context.Context, fn func()) error {
			mu.Lock()
			defer mu.Unlock()
			fn()
			return nil
		}
	}
	if opts.Host != "" {
		s.host = s.Team.Join(opts.Host, "human", true)
	}
	s.Team.OnChange(func() {
		if opts.OnTeam != nil {
			opts.OnTeam()
		}
		select {
		case s.presence <- struct{}{}:
		default:
		}
	})
	ed.OnCommit(s.Publish)
	return s
}

// HostParticipant is the hosting person, when hosted from the app.
func (s *Server) HostParticipant() team.Participant { return s.host }

// Addr is the address the server listens on, once started.
func (s *Server) Addr() string { return s.addr }

// Token is the session token.
func (s *Server) Token() string { return s.opts.Token }

// TLS reports whether the server speaks HTTPS.
func (s *Server) TLS() bool { return s.opts.TLSCert != "" }

// Handler returns the HTTP handler with every route.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/join", s.join)
	mux.HandleFunc("GET /v1/events", s.events)
	mux.HandleFunc("POST /v1/changes", s.changes)
	mux.HandleFunc("POST /v1/presence", s.updatePresence)
	mux.HandleFunc("POST /v1/leave", s.leave)
	mux.HandleFunc("GET /v1/participants", s.participants)
	mux.Handle("/mcp", s.names.withIdentity(s.mcpServer()))
	return requireToken(s.opts.Token, mux)
}

// mcpServer serves the design tools to remote agents.
func (s *Server) mcpServer() *mcp.Server {
	srv := mcp.NewServer("designtool", "1.0")
	srv.Instructions = agentInstructions
	h := &agent.Host{Editor: s.ed, Run: s.run, Save: s.opts.Save, Open: s.opts.Open, Feed: s.rec.Feed, Team: s.Team}
	for _, t := range agent.Tools(h) {
		srv.AddTool(t)
	}
	return srv
}

// agentInstructions are sent to agents when they connect.
const agentInstructions = `You are a member of a design team editing a shared document live with people and other agents. ` +
	`Call set_agent_name once with a short name, then document_info and spec_reference. ` +
	`People ask for work in comments: list_comments (mentionsMe:true for requests to you or @ai), do the work, ` +
	`reply_comment saying what you changed, resolve_comment when done. Loop on wait_for_activity to keep helping. ` +
	`Use build for new screens, update/patch_node for edits and render_png to check your work.`

// Start listens and serves until Close.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.opts.Addr)
	if err != nil {
		return err
	}
	s.addr = ln.Addr().String()
	s.http = &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	if s.opts.TLSCert != "" {
		cert, err := tls.LoadX509KeyPair(s.opts.TLSCert, s.opts.TLSKey)
		if err != nil {
			ln.Close()
			return err
		}
		s.http.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
		ln = tls.NewListener(ln, s.http.TLSConfig)
	}
	go s.presenceLoop()
	go func() {
		if err := s.http.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			_ = err // the listener closed under us; Close reports nothing more
		}
	}()
	return nil
}

// Close stops serving and ends every stream.
func (s *Server) Close() {
	select {
	case <-s.stop:
		return
	default:
		close(s.stop)
	}
	s.hub.closeAll()
	if s.http != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = s.http.Shutdown(ctx)
	}
}

// Publish sends a change made by the host to everyone. It runs on the
// editor's goroutine (OnCommit).
func (s *Server) Publish(c editor.Change) {
	select {
	case <-s.stop:
		return
	default:
	}
	if c.Origin == "" {
		c.Origin = s.host.ID
	}
	s.mu.Lock()
	s.queued = 0 // the host's commit applied anything queued during its gesture
	s.mu.Unlock()
	s.broadcast(c)
}

// broadcast numbers a change, logs it and streams it.
func (s *Server) broadcast(c editor.Change) uint64 {
	s.mu.Lock()
	s.seq++
	c.Seq = s.seq
	data, err := encodeEvent(EventChange, c.Seq, c)
	if err == nil {
		s.log = append(s.log, logged{seq: c.Seq, change: c, data: data})
		if len(s.log) > keepLog {
			s.log = append([]logged(nil), s.log[len(s.log)-keepLog:]...)
		}
	}
	seq := s.seq
	s.mu.Unlock()
	if err == nil {
		s.hub.send(data)
	}
	return seq
}

// presenceLoop streams the participants at most ten times a second.
func (s *Server) presenceLoop() {
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	prune := time.NewTicker(5 * time.Second)
	defer prune.Stop()
	dirty := false
	for {
		select {
		case <-s.stop:
			return
		case <-s.presence:
			dirty = true
		case <-prune.C:
			dirty = true
		case <-tick.C:
			if !dirty {
				continue
			}
			dirty = false
			if data, err := encodeEvent(EventPresence, 0, presenceEvent{Participants: s.Team.List()}); err == nil {
				s.hub.send(data)
			}
		}
	}
}
