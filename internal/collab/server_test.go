package collab

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"designtool/internal/activity"
	"designtool/internal/editor"
	"designtool/internal/model"
)

func TestRejectInvalidChangeBeforeBroadcast(t *testing.T) {
	ed := editor.New(model.NewDocument("Local"))
	s := NewServer(ed, activity.Attach(ed), Options{})
	defer s.Close()
	p := s.Team.Join("Ada", model.AuthorHuman, false)
	req := httptest.NewRequest(http.MethodPost, "/v1/changes", strings.NewReader(`{"nodes":[{"node":null}]}`))
	req.Header.Set("X-Participant", p.ID)
	w := httptest.NewRecorder()
	s.changes(w, req)
	if w.Code != http.StatusBadRequest || len(s.log) != 0 || s.seq != 0 || ed.Dirty {
		t.Fatalf("invalid change: status %d, backlog %d, seq %d, dirty %t", w.Code, len(s.log), s.seq, ed.Dirty)
	}
}

func TestCloseSkipsPendingWork(t *testing.T) {
	ed := editor.New(model.NewDocument("Local"))
	var delayed func()
	s := NewServer(ed, activity.Attach(ed), Options{
		Host: "Ada",
		Run: func(_ context.Context, fn func()) error {
			delayed = fn
			return context.Canceled
		},
	})
	ran := false
	err := s.run(t.Context(), func() { ran = true })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("run = %v, want canceled", err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(s.Close)
	}
	wg.Wait()
	delayed()
	if ran || len(s.Team.List()) != 0 {
		t.Fatal("closed server ran a queued edit or left a stale host")
	}
}

func TestFailedStartRemovesHost(t *testing.T) {
	ed := editor.New(model.NewDocument("Local"))
	s := NewServer(ed, activity.Attach(ed), Options{Host: "Ada", Addr: "missing-port"})
	if err := s.Start(); err == nil {
		s.Close()
		t.Fatal("expected invalid address to fail")
	}
	if len(s.Team.List()) != 0 {
		t.Fatal("host still listed after failure")
	}
}
