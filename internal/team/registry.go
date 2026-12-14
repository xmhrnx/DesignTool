package team

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"designtool/internal/model"
)

// Timeouts after which participants drop out of the list.
const (
	PersonTimeout = 45 * time.Second
	AgentTimeout  = 10 * time.Minute
)

// palette gives participants distinct colors.
var palette = []string{"#e5484d", "#0090ff", "#30a46c", "#f76b15", "#8e4ec6", "#12a594", "#d6409f", "#ffb224", "#3e63dd", "#e54666"}

// Registry is the list of participants. It's safe for concurrent use.
type Registry struct {
	mu       sync.Mutex
	people   map[string]*Participant
	next     int
	onChange func()
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry { return &Registry{people: map[string]*Participant{}} }

// OnChange registers fn to run (on any goroutine) after the list or a
// participant changes.
func (r *Registry) OnChange(fn func()) {
	r.mu.Lock()
	r.onChange = fn
	r.mu.Unlock()
}

func (r *Registry) changed() {
	r.mu.Lock()
	fn := r.onChange
	r.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// NewID returns a short random participant ID.
func NewID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Join adds a participant and returns it with its ID and color.
func (r *Registry) Join(name string, kind model.AuthorKind, host bool) Participant {
	r.mu.Lock()
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Guest"
	}
	if kind == "" {
		kind = model.AuthorHuman
	}
	p := &Participant{ID: NewID(), Name: name, Kind: kind, Color: palette[r.next%len(palette)], Host: host, LastSeen: time.Now()}
	r.next++
	r.people[p.ID] = p
	out := *p
	r.mu.Unlock()
	r.changed()
	return out
}

// Get returns a participant by ID.
func (r *Registry) Get(id string) (Participant, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.people[id]
	if !ok {
		return Participant{}, false
	}
	return p.Clone(), true
}

// Update replaces where a participant is and what it selected.
func (r *Registry) Update(p Participant) bool {
	r.mu.Lock()
	cur, ok := r.people[p.ID]
	if ok {
		p = p.Clone()
		cur.Page, cur.Cursor, cur.Selection, cur.LastSeen = p.Page, p.Cursor, p.Selection, time.Now()
		if p.Action != "" {
			cur.Action = p.Action
		}
	}
	r.mu.Unlock()
	if ok {
		r.changed()
	}
	return ok
}

// Agent records an agent's activity, adding it the first time.
func (r *Registry) Agent(name, action string, nodes []string, page string) {
	r.mu.Lock()
	var cur *Participant
	for _, p := range r.people {
		if p.Kind == model.AuthorAgent && p.Name == name {
			cur = p
		}
	}
	if cur == nil {
		cur = &Participant{ID: NewID(), Name: name, Kind: model.AuthorAgent, Color: palette[r.next%len(palette)]}
		r.next++
		r.people[cur.ID] = cur
	}
	cur.LastSeen = time.Now()
	if len(nodes) > 0 {
		cur.Action = strings.ReplaceAll(action, "_", " ")
		cur.Selection, cur.Page, cur.EditedAt = slices.Clone(nodes), page, time.Now()
	}
	r.mu.Unlock()
	r.changed()
}

// Leave removes a participant.
func (r *Registry) Leave(id string) {
	r.mu.Lock()
	_, ok := r.people[id]
	delete(r.people, id)
	r.mu.Unlock()
	if ok {
		r.changed()
	}
}

// Replace sets the whole list, as received from a server.
func (r *Registry) Replace(list []Participant) {
	r.mu.Lock()
	r.people = map[string]*Participant{}
	for i := range list {
		p := list[i].Clone()
		r.people[p.ID] = &p
	}
	r.mu.Unlock()
	r.changed()
}

// List returns the participants, hosts first, then by name. Stale ones
// are dropped.
func (r *Registry) List() []Participant {
	r.mu.Lock()
	now := time.Now()
	var out []Participant
	for id, p := range r.people {
		limit := PersonTimeout
		if p.Kind == model.AuthorAgent {
			limit = AgentTimeout
		}
		if !p.Host && !p.LastSeen.IsZero() && now.Sub(p.LastSeen) > limit {
			delete(r.people, id)
			continue
		}
		out = append(out, p.Clone())
	}
	r.mu.Unlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].Host != out[j].Host {
			return out[i].Host
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// ColorFor picks a stable color for a name, for comment authors who
// aren't in the session.
func ColorFor(name string) string {
	h := 0
	for _, r := range strings.ToLower(name) {
		h = h*31 + int(r)
	}
	if h < 0 {
		h = -h
	}
	return palette[h%len(palette)]
}
