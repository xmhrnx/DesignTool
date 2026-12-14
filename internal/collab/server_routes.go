package collab

import (
	"encoding/json"
	"net/http"

	"designtool/internal/editor"
	"designtool/internal/fileio"
	"designtool/internal/model"
	"designtool/internal/team"
)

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
		applyErr = s.ed.ApplyRemote(c)
		if applyErr != nil {
			return
		}
		if s.ed.InTransaction() {
			s.mu.Lock()
			if s.queued == 0 {
				s.queued = s.seq + 1
			}
			s.mu.Unlock()
		}
		seq = s.broadcast(c)
		s.rec.Record(c)
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if applyErr != nil {
		http.Error(w, applyErr.Error(), http.StatusBadRequest)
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
