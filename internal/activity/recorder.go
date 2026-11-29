package activity

import (
	"sync"

	"designtool/internal/editor"
	"designtool/internal/model"
)

// Recorder turns document changes into feed events. It remembers which
// messages and resolutions it has seen, so a change carrying a whole
// thread reports only what's new.
type Recorder struct {
	Feed     *Feed
	mu       sync.Mutex
	messages map[string]bool
	resolved map[string]bool
}

// NewRecorder records into feed, treating the document's existing
// comments as already seen.
func NewRecorder(feed *Feed, doc *model.Document) *Recorder {
	r := &Recorder{Feed: feed, messages: map[string]bool{}, resolved: map[string]bool{}}
	r.Reset(doc)
	return r
}

// Reset forgets everything and marks doc's comments as seen, after the
// document was replaced.
func (r *Recorder) Reset(doc *model.Document) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.messages, r.resolved = map[string]bool{}, map[string]bool{}
	if doc == nil {
		return
	}
	for _, t := range doc.Comments {
		for _, m := range t.Messages {
			r.messages[m.ID] = true
		}
		r.resolved[t.ID] = t.Resolved
	}
}

// Record adds the events of one change.
func (r *Recorder) Record(c editor.Change) {
	r.mu.Lock()
	var evs []Event
	for _, t := range c.Threads {
		for i, m := range t.Messages {
			if r.messages[m.ID] {
				continue
			}
			r.messages[m.ID] = true
			kind := Reply
			if i == 0 {
				kind = Comment
			}
			ev := Event{Kind: kind, Actor: m.Author, ThreadID: t.ID, Message: m.ID, Text: m.Text, Mentions: m.Mentions, Time: m.Time}
			if t.NodeID != "" {
				ev.NodeIDs = []string{t.NodeID}
			}
			evs = append(evs, ev)
		}
		if was, ok := r.resolved[t.ID]; (ok && was != t.Resolved) || (!ok && t.Resolved) {
			kind := Reopened
			actor := c.Author
			if t.Resolved {
				kind = Resolved
				if t.ResolvedBy != nil {
					actor = *t.ResolvedBy
				}
			}
			evs = append(evs, Event{Kind: kind, Actor: actor, ThreadID: t.ID, Text: t.Title()})
		}
		r.resolved[t.ID] = t.Resolved
	}
	r.mu.Unlock()
	if len(c.Nodes) > 0 || len(c.Deleted) > 0 || len(c.Orders) > 0 || len(c.Pages) > 0 || len(c.Variables) > 0 || len(c.Styles) > 0 {
		evs = append(evs, Event{Kind: Edit, Actor: c.Author, Label: c.Label, NodeIDs: c.NodeIDs()})
	}
	r.Feed.Add(evs...)
}
