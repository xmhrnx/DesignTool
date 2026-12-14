// Package team tracks who is working on a document: people in the app,
// people connected from elsewhere and AI agents, with where they are
// looking and what they last did.
package team

import (
	"slices"
	"time"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// Participant is one person or agent in a session.
type Participant struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	Kind      model.AuthorKind `json:"kind"`
	Color     string           `json:"color"`
	Page      string           `json:"page,omitempty"`
	Cursor    *geom.Vec        `json:"cursor,omitempty"`    // page coordinates
	Selection []string         `json:"selection,omitempty"` // layers selected or last edited
	Action    string           `json:"action,omitempty"`    // what an agent last did
	Host      bool             `json:"host,omitempty"`
	EditedAt  time.Time        `json:"editedAt,omitzero"` // an agent's last change
	LastSeen  time.Time        `json:"lastSeen"`
}

// Author is the participant as a comment or change author.
func (p Participant) Author() model.Author { return model.Author{Name: p.Name, Kind: p.Kind} }

// Initial is the letter shown in avatars.
func (p Participant) Initial() string {
	for _, r := range p.Name {
		return string(r)
	}
	return "?"
}

// Clone snapshots the mutable presence data before passing it to another goroutine.
func (p Participant) Clone() Participant {
	if p.Cursor != nil {
		cursor := *p.Cursor
		p.Cursor = &cursor
	}
	p.Selection = slices.Clone(p.Selection)
	return p
}
