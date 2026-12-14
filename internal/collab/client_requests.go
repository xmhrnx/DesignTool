package collab

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"designtool/internal/editor"
)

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
	if id := c.Me().ID; id != "" {
		req.Header.Set("X-Participant", id)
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

// send queues a local change for the server, in order.
func (c *Client) send(ch editor.Change) {
	c.mu.Lock()
	ch.Origin = c.me.ID
	joined := c.joined
	c.mu.Unlock()
	if !joined || c.ctx.Err() != nil {
		return
	}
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
