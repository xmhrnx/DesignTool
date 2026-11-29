package session

import (
	"fmt"
	"net"
	"strconv"
	"sync"

	"designtool/internal/collab"
	"designtool/internal/geom"
	"designtool/internal/team"
)

// Mode is how this window shares its document.
type Mode int

// Sharing modes.
const (
	Solo Mode = iota
	Hosting
	Joined
)

// Collab is this window's live session: hosting one, or joined to one.
type Collab struct {
	s      *Session
	mu     sync.Mutex
	mode   Mode
	server *collab.Server
	client *collab.Client
	status collab.Status
	err    error
	meID   string
}

// Mode reports whether the window hosts, joined or works alone.
func (c *Collab) Mode() Mode {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.mode
}

// Status is the connection state of a joined session, and its error.
func (c *Collab) Status() (collab.Status, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.status, c.err
}

// MeID is this window's participant ID.
func (c *Collab) MeID() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.meID
}

// Server is the hosted session, or nil.
func (c *Collab) Server() *collab.Server {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.server
}

// Client is the joined session, or nil.
func (c *Collab) Client() *collab.Client {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.client
}

// Host starts sharing the open document on port; public listens on
// every network interface, else only this computer.
func (c *Collab) Host(port int, public bool, token string) error {
	c.Stop()
	host := "127.0.0.1"
	if public {
		host = "0.0.0.0"
	}
	s := c.s
	srv := collab.NewServer(s.Editor, s.Rec, collab.Options{
		Addr: net.JoinHostPort(host, strconv.Itoa(port)), Token: token, Host: s.Editor.Me().Name,
		Run: s.App.RunOnUI, Team: s.Team, OnTeam: s.invalidate,
	})
	if err := srv.Start(); err != nil {
		return fmt.Errorf("start sharing: %w", err)
	}
	c.mu.Lock()
	c.mode, c.server, c.meID = Hosting, srv, srv.HostParticipant().ID
	c.mu.Unlock()
	return nil
}

// Join connects to someone's session; the open document is replaced
// by the shared one.
func (c *Collab) Join(address, token string) error {
	c.Stop()
	s := c.s
	cl, err := collab.NewClient(s.Editor, s.Rec, collab.ClientOptions{
		URL: address, Token: token, Name: s.Editor.Me().Name, Team: s.Team,
		Post: s.App.Post,
		OnStatus: func(st collab.Status, err error) {
			c.mu.Lock()
			c.status, c.err = st, err
			c.mu.Unlock()
			s.invalidate()
		},
	})
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.mode, c.client = Joined, cl
	c.mu.Unlock()
	if err := cl.Join(); err != nil {
		c.mu.Lock()
		c.mode, c.client = Solo, nil
		c.mu.Unlock()
		return err
	}
	c.mu.Lock()
	c.meID = cl.Me().ID
	c.mu.Unlock()
	return nil
}

// Stop ends hosting or leaves the session; the document stays open.
func (c *Collab) Stop() {
	c.mu.Lock()
	srv, cl := c.server, c.client
	c.server, c.client, c.mode, c.meID, c.status, c.err = nil, nil, Solo, "", "", nil
	c.mu.Unlock()
	if srv != nil {
		srv.Close()
	}
	if cl != nil {
		cl.Leave()
	}
	c.s.Team.Replace(nil)
}

// SetPresence publishes where this user is looking.
func (c *Collab) SetPresence(cursor *geom.Vec) {
	s := c.s
	sel := s.Editor.Selection()
	page := s.Editor.PageID
	switch c.Mode() {
	case Hosting:
		id := c.MeID()
		s.Team.Update(team.Participant{ID: id, Page: page, Cursor: cursor, Selection: sel})
	case Joined:
		if cl := c.Client(); cl != nil {
			cl.SetPresence(page, cursor, sel)
		}
	}
}
