package dialogs

import (
	"fmt"
	"net"

	"designtool/internal/collab"
)

// addresses lists the URLs others can use to reach this computer.
func addresses(srv *collab.Server) []string {
	if srv == nil {
		return nil
	}
	host, port, err := net.SplitHostPort(srv.Addr())
	if err != nil {
		return []string{srv.Addr()}
	}
	scheme := "http://"
	if srv.TLS() {
		scheme = "https://"
	}
	if host != "0.0.0.0" && host != "::" {
		return []string{scheme + srv.Addr()}
	}
	var out []string
	if ifaces, err := net.InterfaceAddrs(); err == nil {
		for _, a := range ifaces {
			if ipn, ok := a.(*net.IPNet); ok && !ipn.IP.IsLoopback() && ipn.IP.To4() != nil {
				out = append(out, scheme+net.JoinHostPort(ipn.IP.String(), port))
			}
		}
	}
	return append(out, scheme+net.JoinHostPort("127.0.0.1", port))
}

// invite is the text to send collaborators.
func (d *Share) invite() string {
	srv := d.s.Collab.Server()
	if srv == nil {
		return ""
	}
	addrs := addresses(srv)
	return fmt.Sprintf("Join my Design Tool session for %q\n\nPeople: File ▸ Share… ▸ Join, address %s, token %s\n  or run: designtool join -token %s %s\n\n%s",
		d.s.Editor.Doc.Name, addrs[0], srv.Token(), srv.Token(), addrs[0], d.agentSetup())
}

// agentSetup tells an AI agent how to connect.
func (d *Share) agentSetup() string {
	srv := d.s.Collab.Server()
	if srv == nil {
		return ""
	}
	addr := addresses(srv)[0]
	return fmt.Sprintf("AI agents (MCP): %s/mcp?name=Claude with header \"Authorization: Bearer %s\"\n  Claude Code: claude mcp add --transport http designtool %s/mcp?name=Claude --header \"Authorization: Bearer %s\"",
		addr, srv.Token(), addr, srv.Token())
}
