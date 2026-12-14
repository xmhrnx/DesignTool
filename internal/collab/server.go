package collab

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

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
	ed         *editor.Editor
	rec        *activity.Recorder
	Team       *team.Registry
	opts       Options
	run        agent.Runner
	hub        *hub
	names      agentNames
	mu         sync.Mutex // seq, log, queued
	seq        uint64
	log        []logged
	queued     uint64 // first seq applied while the host had a gesture open
	host       team.Participant
	http       *http.Server
	addr       string
	presence   chan struct{}
	ctx        context.Context
	cancel     context.CancelFunc
	closeOnce  sync.Once
	unregister func()
}

// NewServer prepares a server for ed. The host's own commits are
// published through Publish, which the server registers with OnCommit.
func NewServer(ed *editor.Editor, rec *activity.Recorder, opts Options) *Server {
	reg := opts.Team
	if reg == nil {
		reg = team.NewRegistry()
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &Server{ctx: ctx, cancel: cancel, ed: ed, rec: rec, Team: reg, opts: opts, hub: newHub(),
		presence: make(chan struct{}, 1)}
	s.run = sessionRunner(ctx, opts.Run)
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
	s.unregister = ed.OnCommit(s.Publish)
	return s
}

// sessionRunner skips queued UI work if the caller disconnects or the
// host stops sharing before the UI can service it.
func sessionRunner(session context.Context, run agent.Runner) agent.Runner {
	if run == nil {
		var mu sync.Mutex
		run = func(_ context.Context, fn func()) error {
			mu.Lock()
			defer mu.Unlock()
			fn()
			return nil
		}
	}
	return func(ctx context.Context, fn func()) error {
		if err := run(ctx, func() {
			if session.Err() == nil && ctx.Err() == nil {
				fn()
			}
		}); err != nil {
			return err
		}
		if err := session.Err(); err != nil {
			return err
		}
		return ctx.Err()
	}
}

// HostParticipant is the hosting person, when hosted from the app.
func (s *Server) HostParticipant() team.Participant { return s.host }

// Addr is the address the server listens on, once started.
func (s *Server) Addr() string { return s.addr }

// Token is the session token.
func (s *Server) Token() string { return s.opts.Token }

// TLS reports whether the server speaks HTTPS.
func (s *Server) TLS() bool { return s.opts.TLSCert != "" }

// Start listens and serves until Close.
func (s *Server) Start() error {
	if s.ctx.Err() != nil || s.http != nil {
		return errors.New("session server already started or closed")
	}
	ln, err := net.Listen("tcp", s.opts.Addr)
	if err != nil {
		s.Close()
		return err
	}
	s.addr = ln.Addr().String()
	s.http = &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return s.ctx },
	}
	if s.opts.TLSCert != "" {
		cert, err := tls.LoadX509KeyPair(s.opts.TLSCert, s.opts.TLSKey)
		if err != nil {
			ln.Close()
			s.Close()
			return err
		}
		s.http.TLSConfig = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
		ln = tls.NewListener(ln, s.http.TLSConfig)
	}
	go s.presenceLoop()
	go func() {
		if err := s.http.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("serve collaboration session", "error", err)
			s.Close()
		}
	}()
	return nil
}

// Close stops serving and ends every stream.
func (s *Server) Close() {
	s.closeOnce.Do(func() {
		s.cancel()
		s.unregister()
		s.Team.OnChange(s.opts.OnTeam)
		if s.host.ID != "" {
			s.Team.Leave(s.host.ID)
		}
		s.hub.closeAll()
		if s.http != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if err := s.http.Shutdown(ctx); err != nil {
				_ = s.http.Close()
			}
		}
	})
}
