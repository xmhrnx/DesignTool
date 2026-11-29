package collab

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"designtool/internal/editor"
	"designtool/internal/fileio"
	"designtool/internal/model"
	"designtool/internal/team"
)

// maxChange bounds one change's size (images included).
const maxChange = 64 << 20

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// join registers a participant and hands it the document.
func (s *Server) join(w http.ResponseWriter, r *http.Request) {
	var req joinRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		http.Error(w, "bad join request", http.StatusBadRequest)
		return
	}
	p := s.Team.Join(req.Name, model.AuthorHuman, false)
	var resp joinResponse
	var encErr error
	err := s.run(r.Context(), func() {
		resp.Document, encErr = fileio.Encode(s.ed.Doc)
		s.mu.Lock()
		resp.Seq = s.seq
		if s.queued > 0 {
			resp.Seq = s.queued - 1
		}
		s.mu.Unlock()
	})
	if err == nil {
		err = encErr
	}
	if err != nil {
		s.Team.Leave(p.ID)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	resp.Participant = p
	writeJSON(w, resp)
}

// changes applies a participant's change and passes it on.
func (s *Server) changes(w http.ResponseWriter, r *http.Request) {
	var c editor.Change
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxChange)).Decode(&c); err != nil {
		http.Error(w, "bad change: "+err.Error(), http.StatusBadRequest)
		return
	}
	p, ok := s.Team.Get(r.Header.Get("X-Participant"))
	if !ok {
		http.Error(w, "unknown participant: join first", http.StatusForbidden)
		return
	}
	c.Origin = p.ID
	if c.Author.Kind != model.AuthorAgent {
		c.Author = p.Author() // agents working through a person's app keep their name
	}
	var seq uint64
	var applyErr error
	err := s.run(r.Context(), func() {
		if s.ed.InTransaction() {
			s.mu.Lock()
			if s.queued == 0 {
				s.queued = s.seq + 1
			}
			s.mu.Unlock()
		}
		applyErr = s.ed.ApplyRemote(c)
		seq = s.broadcast(c)
		s.rec.Record(c)
	})
	if err == nil {
		err = applyErr
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, changeResponse{Seq: seq})
}

// updatePresence records where a participant is.
func (s *Server) updatePresence(w http.ResponseWriter, r *http.Request) {
	var p team.Participant
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&p); err != nil {
		http.Error(w, "bad presence", http.StatusBadRequest)
		return
	}
	if !s.Team.Update(p) {
		http.Error(w, "unknown participant: join again", http.StatusGone)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) leave(w http.ResponseWriter, r *http.Request) {
	s.Team.Leave(r.Header.Get("X-Participant"))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) participants(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, s.Team.List())
}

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
