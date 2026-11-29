package activity

import (
	"context"
	"testing"
	"time"

	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
)

func TestRecorderAndWait(t *testing.T) {
	e := editor.New(model.NewDocument("x"))
	feed := NewFeed()
	rec := NewRecorder(feed, e.Doc)
	e.OnCommit(rec.Record)
	start := feed.Seq()
	done := make(chan []Event)
	go func() {
		done <- feed.Wait(context.Background(), start, func(ev Event) bool { return ev.ForReader("Claude", true) }, 10, 2*time.Second)
	}()
	time.Sleep(20 * time.Millisecond)
	e.Insert(nil, -1, editor.NewNode(model.TypeRectangle))
	th, _ := e.AddComment("@ai please tidy this", "", geom.V(0, 0))
	got := <-done
	if len(got) != 1 || got[0].Kind != Comment || got[0].ThreadID != th.ID {
		t.Fatalf("waited events = %+v", got)
	}
	e.Reply(th.ID, "on it")
	e.ResolveComment(th.ID, true)
	all := feed.Since(start, nil, 0)
	kinds := ""
	for _, ev := range all {
		kinds += string(ev.Kind) + " "
	}
	if kinds != "edit comment reply resolved " {
		t.Fatalf("kinds = %q", kinds)
	}
}
