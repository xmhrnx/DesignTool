package agent

import (
	"context"
	"strings"
	"sync"

	"designtool/internal/model"
)

// identityKey carries an agent's identity in a request context.
type identityKey struct{}

// Identity names the agent calling a tool: a display name and the MCP
// session it came from.
type Identity struct {
	Name    string
	Session string
}

// WithIdentity returns ctx carrying the caller's identity; servers set
// it per request.
func WithIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, identityKey{}, id)
}

// identityFrom reads the identity set by the server, if any.
func identityFrom(ctx context.Context) Identity {
	id, _ := ctx.Value(identityKey{}).(Identity)
	return id
}

// names remembers names agents chose with set_agent_name, per session.
type names struct {
	mu   sync.Mutex
	set  map[string]string
	only string // without sessions (stdio, in-app), one shared name
}

func (n *names) get(id Identity) string {
	n.mu.Lock()
	defer n.mu.Unlock()
	if v := n.set[id.Session]; v != "" && id.Session != "" {
		return v
	}
	if id.Name != "" {
		return id.Name
	}
	if n.only != "" {
		return n.only
	}
	return "AI agent"
}

func (n *names) put(id Identity, name string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if id.Session == "" {
		n.only = name
		return
	}
	if n.set == nil {
		n.set = map[string]string{}
	}
	n.set[id.Session] = name
}

// author is the comment and change author for a caller.
func (t *tools) author(ctx context.Context) model.Author {
	return model.Author{Name: strings.TrimSpace(t.names.get(identityFrom(ctx))), Kind: model.AuthorAgent}
}
