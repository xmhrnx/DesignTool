// Package activity is the feed of what happens in a document: comments,
// replies, resolutions and edits, with who did them. AI agents read it
// (or wait on it) to work alongside people.
package activity

import (
	"time"

	"designtool/internal/model"
)

// Kind is the kind of an event.
type Kind string

// Event kinds.
const (
	Comment  Kind = "comment"  // a new thread
	Reply    Kind = "reply"    // a message added to a thread
	Resolved Kind = "resolved" // a thread resolved
	Reopened Kind = "reopened" // a thread reopened
	Edit     Kind = "edit"     // layers or the document changed
	Joined   Kind = "joined"   // someone joined the session
	Left     Kind = "left"     // someone left
)

// Event is one thing that happened.
type Event struct {
	Seq      uint64       `json:"seq"`
	Time     time.Time    `json:"time"`
	Kind     Kind         `json:"kind"`
	Actor    model.Author `json:"actor"`
	ThreadID string       `json:"threadId,omitempty"`
	Message  string       `json:"messageId,omitempty"`
	Text     string       `json:"text,omitempty"`
	Mentions []string     `json:"mentions,omitempty"`
	Label    string       `json:"label,omitempty"`
	NodeIDs  []string     `json:"nodeIds,omitempty"`
}

// ForReader reports whether the event addresses a reader: it mentions
// them (by name, @all, or @ai for agents) in a thread.
func (e Event) ForReader(name string, agent bool) bool {
	m := model.Message{Mentions: e.Mentions}
	return m.MentionsReader(name, agent)
}
