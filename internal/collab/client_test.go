package collab

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"designtool/internal/activity"
	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
)

func TestPresenceSnapshots(t *testing.T) {
	c := &Client{}
	pos, selection := geom.V(10, 20), []string{"frame"}
	c.SetPresence("page", &pos, selection)
	pos = geom.V(0, 0)
	selection[0] = "other"
	for _, beat := range []bool{false, true} {
		got, send := c.nextPresence(beat)
		if !send || got.Page != "page" || got.Cursor == nil || *got.Cursor != geom.V(10, 20) ||
			len(got.Selection) != 1 || got.Selection[0] != "frame" {
			t.Fatalf("heartbeat %v: send = %v, presence = %+v", beat, send, got)
		}
		if _, send := c.nextPresence(false); send {
			t.Fatal("sent unchanged presence before heartbeat")
		}
	}
}

func TestLeaveSkipsPendingEvents(t *testing.T) {
	var pending []func()
	ed := editor.New(model.NewDocument("Local"))
	c, err := NewClient(ed, activity.Attach(ed), ClientOptions{
		URL:  "localhost:7700",
		Post: func(fn func()) { pending = append(pending, fn) },
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, event := range []sseEvent{
		{EventChange, []byte(`{"seq":1,"documentName":"Remote"}`)},
		{EventPresence, []byte(`{"participants":[{"id":"remote"}]}`)},
	} {
		if err := c.handle(event); err != nil {
			t.Fatal(err)
		}
	}
	c.Leave()
	for _, fn := range pending {
		fn()
	}
	if ed.Doc.Name != "Local" || len(c.Team.List()) != 0 {
		t.Fatal("previous session changed the document or participants after leaving")
	}
}

func TestStreamUsesBearerHeaderOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("token") || r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("stream should send credentials only in the authorization header")
		}
	}))
	defer srv.Close()
	ed := editor.New(model.NewDocument("Local"))
	c, err := NewClient(ed, activity.Attach(ed), ClientOptions{URL: srv.URL, Token: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Leave()
	if err := c.stream1(); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF from empty stream, got %v", err)
	}
}
