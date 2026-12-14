package collab

import (
	"time"

	"designtool/internal/editor"
)

// Publish sends a change made by the host to everyone. It runs on the
// editor's goroutine (OnCommit).
func (s *Server) Publish(c editor.Change) {
	select {
	case <-s.ctx.Done():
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
		s.log = append(s.log, logged{seq: c.Seq, data: data})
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
		case <-s.ctx.Done():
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
