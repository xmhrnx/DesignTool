package editor

import "designtool/internal/model"

// Me returns who the local user is.
func (e *Editor) Me() model.Author {
	if e.me.Name == "" {
		return model.Author{Name: "You", Kind: model.AuthorHuman}
	}
	return e.me
}

// SetMe sets the local user's identity.
func (e *Editor) SetMe(a model.Author) { e.me = a }

// Actor returns who the current changes are made by: an agent while
// one of its tool calls runs, else the local user.
func (e *Editor) Actor() model.Author {
	if e.actor != nil {
		return *e.actor
	}
	return e.Me()
}

// As runs fn with a as the author of the changes and comments it makes.
func (e *Editor) As(a model.Author, fn func()) {
	prev := e.actor
	e.actor = &a
	defer func() { e.actor = prev }()
	fn()
}
