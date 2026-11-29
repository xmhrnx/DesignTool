// Package collab lets several people and AI agents work on one document
// at once. A Server hosts the document (inside the app or headless) and
// streams changes and presence; a Client joins it from another app.
// The wire protocol is JSON over HTTP with server-sent events:
//
//	POST /v1/join      {name}            -> {participant, seq, document}
//	GET  /v1/events?since=N              -> event stream: change, presence, reset
//	POST /v1/changes   editor.Change     -> {seq}
//	POST /v1/presence  team.Participant
//	POST /v1/leave
//	POST /mcp                            -> the design tools for AI agents
//
// Every request carries the session token as "Authorization: Bearer".
package collab

import (
	"encoding/json"

	"designtool/internal/editor"
	"designtool/internal/team"
)

// Event types on the stream.
const (
	EventChange   = "change"
	EventPresence = "presence"
	EventReset    = "reset" // the client fell too far behind: join again
)

// joinRequest asks to join a session.
type joinRequest struct {
	Name string `json:"name"`
}

// joinResponse is the document a joining client starts from.
type joinResponse struct {
	Participant team.Participant `json:"participant"`
	Seq         uint64           `json:"seq"`
	Document    json.RawMessage  `json:"document"`
}

// changeResponse acknowledges a change.
type changeResponse struct {
	Seq uint64 `json:"seq"`
}

// presenceEvent carries everyone in the session.
type presenceEvent struct {
	Participants []team.Participant `json:"participants"`
}

// logged is a change with its place in the shared order.
type logged struct {
	seq    uint64
	change editor.Change
	data   []byte // the encoded event
}
