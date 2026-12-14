package collab

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sync"

	"github.com/xmhrnx/giode/v2/services/mcp"

	"designtool/internal/agent"
)

// mcpServer serves the design tools to remote agents.
func (s *Server) mcpServer() *mcp.Server {
	srv := mcp.NewServer("designtool", "1.0")
	srv.Instructions = agentInstructions
	h := &agent.Host{Editor: s.ed, Run: s.run, Save: s.opts.Save, Open: s.opts.Open, Feed: s.rec.Feed, Team: s.Team}
	for _, t := range agent.Tools(h) {
		srv.AddTool(t)
	}
	return srv
}

// agentInstructions are sent to agents when they connect.
const agentInstructions = `You are a member of a design team editing a shared document live with people and other agents. ` +
	`Call set_agent_name once with a short name, then document_info and spec_reference. ` +
	`People ask for work in comments: list_comments (mentionsMe:true for requests to you or @ai), do the work, ` +
	`reply_comment saying what you changed, resolve_comment when done. Loop on wait_for_activity to keep helping. ` +
	`Use build for new screens, update/patch_node for edits and render_png to check your work.`

// agentNames maps MCP sessions to the names their clients announced.
type agentNames struct {
	mu    sync.Mutex
	names map[string]string
}

// sessionWriter catches the session ID the MCP server hands out.
type sessionWriter struct {
	http.ResponseWriter
	onHeader func(http.Header)
	done     bool
}

func (w *sessionWriter) WriteHeader(code int) {
	if !w.done {
		w.done = true
		w.onHeader(w.Header())
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *sessionWriter) Write(b []byte) (int, error) {
	if !w.done {
		w.done = true
		w.onHeader(w.Header())
	}
	return w.ResponseWriter.Write(b)
}

// withIdentity tells the design tools which agent is calling: the
// "name" query parameter or X-Agent-Name header, else the client name
// the agent's MCP client gave when it connected.
func (n *agentNames) withIdentity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if h := r.Header.Get("X-Agent-Name"); h != "" {
			name = h
		}
		sid := r.Header.Get("Mcp-Session-Id")
		if r.Method == http.MethodPost && sid == "" {
			body, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
			if err == nil {
				r.Body = io.NopCloser(bytes.NewReader(body))
				if client := clientName(body); client != "" {
					w = &sessionWriter{ResponseWriter: w, onHeader: func(h http.Header) {
						if id := h.Get("Mcp-Session-Id"); id != "" {
							n.put(id, firstNonEmpty(name, client))
						}
					}}
				}
			}
		}
		if name == "" {
			name = n.get(sid)
		}
		ctx := agent.WithIdentity(r.Context(), agent.Identity{Name: name, Session: sid})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (n *agentNames) put(sid, name string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.names == nil {
		n.names = map[string]string{}
	}
	n.names[sid] = name
}

func (n *agentNames) get(sid string) string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.names[sid]
}

// clientName reads clientInfo.name from an MCP initialize request.
func clientName(body []byte) string {
	var req struct {
		Method string `json:"method"`
		Params struct {
			ClientInfo struct {
				Name string `json:"name"`
			} `json:"clientInfo"`
		} `json:"params"`
	}
	if json.Unmarshal(body, &req) != nil || req.Method != "initialize" {
		return ""
	}
	return req.Params.ClientInfo.Name
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
