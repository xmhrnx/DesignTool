package collab

import (
	"net/http"
	"strings"
	"time"

	"designtool/internal/geom"
	"designtool/internal/team"
)

// SetPresence updates where this participant is; it's sent at most ten
// times a second.
func (c *Client) SetPresence(page string, cursor *geom.Vec, selection []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p := c.me
	p.Page, p.Cursor, p.Selection = page, cursor, selection
	c.pres = p.Clone()
	c.dirty = true
}

// nextPresence keeps the last position on heartbeats even after the
// pending update has been sent. SetPresence replaces the entire snapshot.
func (c *Client) nextPresence(heartbeat bool) (team.Participant, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	send := heartbeat || c.dirty
	c.dirty = false
	return c.pres, send
}

func (c *Client) presenceLoop() {
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	heartbeat := time.NewTicker(10 * time.Second)
	defer heartbeat.Stop()
	for {
		var beat bool
		select {
		case <-c.ctx.Done():
			return
		case <-heartbeat.C:
			beat = true
		case <-tick.C:
		}
		p, send := c.nextPresence(beat)
		if !send {
			continue
		}
		if err := c.request(c.ctx, http.MethodPost, "/v1/presence", p, nil); err != nil && strings.Contains(err.Error(), "410") {
			c.status(Reconnecting, err)
		}
	}
}
