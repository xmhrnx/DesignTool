package collab

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"designtool/internal/activity"
	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
)

// loop runs functions one at a time, like a UI goroutine.
type loop chan func()

func newLoop(t *testing.T) loop {
	done := t.Context().Done()
	l := make(loop, 256)
	go func() {
		for {
			select {
			case <-done:
				return
			case fn := <-l:
				fn()
			}
		}
	}()
	return l
}

func (l loop) post(fn func()) { l <- fn }

func (l loop) do(fn func()) {
	done := make(chan struct{})
	l <- func() { fn(); close(done) }
	<-done
}

// eventually polls cond on the loop until it holds.
func eventually(t *testing.T, l loop, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		ok := false
		l.do(func() { ok = cond() })
		if ok {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestSessionRoundTrip(t *testing.T) {
	hostLoop, guestLoop := newLoop(t), newLoop(t)
	hostEd := editor.New(model.NewDocument("Shared"))
	hostRec := activity.Attach(hostEd)
	srv := NewServer(hostEd, hostRec, Options{Addr: "127.0.0.1:0", Token: "secret", Host: "Ada",
		Run: func(_ ctxT, fn func()) error { hostLoop.do(fn); return nil }})
	if err := srv.Start(); err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	var frameID string
	hostLoop.do(func() {
		f, _ := hostEd.Insert(nil, -1, editor.NewNode(model.TypeFrame))
		frameID = f.ID
	})

	guestEd := editor.New(model.NewDocument("empty"))
	guestRec := activity.Attach(guestEd)
	cl, err := NewClient(guestEd, guestRec, ClientOptions{URL: srv.Addr(), Token: "secret", Name: "Grace", Post: guestLoop.post})
	if err != nil {
		t.Fatal(err)
	}
	if err := cl.Join(); err != nil {
		t.Fatal(err)
	}
	defer cl.Leave()
	eventually(t, guestLoop, "guest has the frame", func() bool { return guestEd.Node(frameID) != nil })

	// Guest edits flow to the host.
	var rectID string
	guestLoop.do(func() {
		r, _ := guestEd.Insert(guestEd.Node(frameID), -1, editor.NewNode(model.TypeRectangle))
		rectID = r.ID
	})
	eventually(t, hostLoop, "host has the guest's rectangle", func() bool {
		n := hostEd.Node(rectID)
		return n != nil && n.Parent() != nil && n.Parent().ID == frameID
	})
	if !strings.Contains(rectID, cl.Me().ID[:4]) {
		t.Fatalf("guest ID %q isn't tagged", rectID)
	}

	// Host comments flow to the guest, with the author.
	hostLoop.do(func() {
		hostEd.SetMe(srv.HostParticipant().Author())
		hostEd.AddComment("Can someone tidy this? @ai", frameID, geom.V(10, 10))
	})
	eventually(t, guestLoop, "guest sees the comment", func() bool {
		return len(guestEd.Doc.Comments) == 1 && guestEd.Doc.Comments[0].Messages[0].Author.Name == "Ada"
	})

	// A remote agent reads the comment over MCP and replies under its name.
	sid := mcpInit(t, srv, "Claude")
	out := mcpCall(t, srv, sid, "list_comments", `{"mentionsMe":true}`)
	if !strings.Contains(out, "tidy this") {
		t.Fatalf("agent didn't see the comment: %s", out)
	}
	thread := guestEd.Doc.Comments[0].ID
	mcpCall(t, srv, sid, "reply_comment", `{"thread":"`+thread+`","text":"Done: aligned and spaced."}`)
	eventually(t, guestLoop, "guest sees the agent's reply", func() bool {
		ms := guestEd.Doc.Thread(thread).Messages
		return len(ms) == 2 && ms[1].Author.Name == "Claude" && ms[1].Author.Kind == model.AuthorAgent
	})
	if evs := guestRec.Feed.Since(0, func(e activity.Event) bool { return e.Kind == activity.Reply }, 0); len(evs) != 1 {
		t.Fatalf("guest feed replies = %d", len(evs))
	}
	found := false
	for _, p := range srv.Team.List() {
		found = found || (p.Name == "Claude" && p.Kind == model.AuthorAgent)
	}
	if !found {
		t.Fatal("agent missing from participants")
	}

	// Without the token, nothing works.
	resp, err := http.Post("http://"+srv.Addr()+"/v1/join", "application/json", strings.NewReader(`{"name":"Eve"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("no token: status %d", resp.StatusCode)
	}
}

func mcpPost(t *testing.T, srv *Server, sid, body string) (string, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, "http://"+srv.Addr()+"/mcp", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if sid != "" {
		req.Header.Set("Mcp-Session-Id", sid)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return string(data), resp.Header.Get("Mcp-Session-Id")
}

func mcpInit(t *testing.T, srv *Server, name string) string {
	_, sid := mcpPost(t, srv, "", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"`+name+`","version":"1"}}}`)
	if sid == "" {
		t.Fatal("no MCP session")
	}
	return sid
}

func mcpCall(t *testing.T, srv *Server, sid, tool, args string) string {
	body, _ := mcpPost(t, srv, sid, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"`+tool+`","arguments":`+args+`}}`)
	var resp struct {
		Result struct {
			Content []struct{ Text string } `json:"content"`
			IsError bool                    `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatalf("%s: %v: %s", tool, err, body)
	}
	if resp.Result.IsError || len(resp.Result.Content) == 0 {
		t.Fatalf("%s failed: %s", tool, body)
	}
	return resp.Result.Content[0].Text
}
