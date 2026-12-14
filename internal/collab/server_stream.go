package collab

import (
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// events streams changes after "since", then live changes and presence.
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	since, _ := strconv.ParseUint(r.URL.Query().Get("since"), 10, 64)
	sub := s.hub.add()
	defer s.hub.remove(sub)
	s.mu.Lock()
	var backlog [][]byte
	reset := len(s.log) > 0 && since+1 < s.log[0].seq && since < s.seq
	last := since
	if !reset {
		for _, l := range s.log {
			if l.seq > since {
				backlog = append(backlog, l.data)
				last = l.seq
			}
		}
	}
	s.mu.Unlock()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	if reset {
		data, _ := encodeEvent(EventReset, 0, map[string]string{"reason": "fell behind"})
		_, _ = w.Write(data)
		flusher.Flush()
		return
	}
	for _, d := range backlog {
		if _, err := w.Write(d); err != nil {
			return
		}
	}
	if data, err := encodeEvent(EventPresence, 0, presenceEvent{Participants: s.Team.List()}); err == nil {
		_, _ = w.Write(data)
	}
	flusher.Flush()
	ping := time.NewTicker(15 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-r.Context().Done():
			return
		case data, ok := <-sub.ch:
			if !ok {
				return
			}
			if seq := eventSeq(data); seq > 0 && seq <= last {
				continue // already sent from the backlog
			}
			if _, err := w.Write(data); err != nil {
				return
			}
			flusher.Flush()
		case <-ping.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// eventSeq reads the "id:" line of an encoded event.
func eventSeq(data []byte) uint64 {
	if len(data) < 4 || string(data[:4]) != "id: " {
		return 0
	}
	end := 4
	for end < len(data) && data[end] != '\n' {
		end++
	}
	n, _ := strconv.ParseUint(string(data[4:end]), 10, 64)
	return n
}
