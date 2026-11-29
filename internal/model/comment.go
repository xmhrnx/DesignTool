package model

import (
	"regexp"
	"strings"
	"time"
)

// AuthorKind says whether a person or an AI agent wrote something.
type AuthorKind string

// Author kinds.
const (
	AuthorHuman AuthorKind = "human"
	AuthorAgent AuthorKind = "agent"
)

// Author identifies who wrote a comment or made a change.
type Author struct {
	Name string     `json:"name"`
	Kind AuthorKind `json:"kind,omitempty"`
}

// Thread is a comment thread pinned to a layer or to a point on a page.
type Thread struct {
	ID     string `json:"id"`
	PageID string `json:"pageId"`
	// NodeID pins the thread to a layer; X and Y are then relative to
	// the layer's top left, else page coordinates.
	NodeID     string    `json:"nodeId,omitempty"`
	X          float64   `json:"x"`
	Y          float64   `json:"y"`
	Resolved   bool      `json:"resolved,omitempty"`
	ResolvedBy *Author   `json:"resolvedBy,omitempty"`
	Messages   []Message `json:"messages"`
}

// Message is one comment in a thread; the first one opens it.
type Message struct {
	ID       string    `json:"id"`
	Author   Author    `json:"author"`
	Text     string    `json:"text"`
	Time     time.Time `json:"time"`
	Edited   bool      `json:"edited,omitempty"`
	Mentions []string  `json:"mentions,omitempty"`
}

// Everyone are the mention names that address every reader; Agents
// those that address every AI agent.
var (
	Everyone = []string{"all", "everyone", "team"}
	Agents   = []string{"ai", "agent", "agents", "bot", "bots"}
)

var mentionRe = regexp.MustCompile(`(?:^|[\s(])@([\p{L}\p{N}_.\-]+)`)

// ParseMentions returns the names mentioned with @ in text, lowercased.
func ParseMentions(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range mentionRe.FindAllStringSubmatch(text, -1) {
		name := strings.ToLower(strings.TrimRight(m[1], ".-"))
		if name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// Mentions reports whether the message addresses a reader named name:
// by name, by @all, or by @ai when the reader is an agent.
func (m Message) MentionsReader(name string, agent bool) bool {
	name = strings.ToLower(strings.ReplaceAll(name, " ", ""))
	for _, x := range m.Mentions {
		if x == name || contains(Everyone, x) || (agent && contains(Agents, x)) {
			return true
		}
		// "@claude" matches a reader named "Claude Code".
		if len(x) >= 3 && strings.HasPrefix(name, x) {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Title is the thread's first message, for lists.
func (t *Thread) Title() string {
	if len(t.Messages) == 0 {
		return ""
	}
	return t.Messages[0].Text
}

// Clone deep-copies the thread.
func (t *Thread) Clone() *Thread {
	c := *t
	c.Messages = append([]Message(nil), t.Messages...)
	for i := range c.Messages {
		c.Messages[i].Mentions = append([]string(nil), t.Messages[i].Mentions...)
	}
	if t.ResolvedBy != nil {
		a := *t.ResolvedBy
		c.ResolvedBy = &a
	}
	return &c
}

// Thread finds a comment thread by ID.
func (d *Document) Thread(id string) *Thread {
	for _, t := range d.Comments {
		if t.ID == id {
			return t
		}
	}
	return nil
}
