package collab

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"designtool/internal/editor"
)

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
	q := url.Values{"since": {strconv.FormatUint(c.seq.Load(), 10)}}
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
			if c.ctx.Err() != nil {
				return
			}
			if err := c.ed.ApplyRemote(ch); err != nil {
				c.cancel()
				c.unregister()
				c.status(Disconnected, fmt.Errorf("apply change %d: %w", ch.Seq, err))
				return
			}
			if ch.Origin != c.Me().ID {
				c.rec.Record(ch)
			}
		})
	case EventPresence:
		var p presenceEvent
		if err := json.Unmarshal(ev.data, &p); err != nil {
			return err
		}
		c.opts.Post(func() {
			if c.ctx.Err() == nil {
				c.Team.Replace(p.Participants)
			}
		})
	case EventReset:
		return errReset
	}
	return nil
}
