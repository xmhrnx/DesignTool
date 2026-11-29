package editor

import (
	"fmt"
	"strings"
	"time"

	"designtool/internal/geom"
	"designtool/internal/model"
)

// AddComment opens a thread on the current page at page point at,
// pinned to the layer nodeID when given, and returns it.
func (e *Editor) AddComment(text string, nodeID string, at geom.Vec) (*model.Thread, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("a comment needs text")
	}
	t := &model.Thread{PageID: e.PageID, X: at.X, Y: at.Y}
	if nodeID != "" {
		n := e.Doc.Node(nodeID)
		if n == nil {
			return nil, fmt.Errorf("layer %q not found", nodeID)
		}
		t.PageID = e.Doc.PageOf(nodeID).ID
		local := n.WorldTransform().Invert().Apply(at)
		t.NodeID, t.X, t.Y = nodeID, local.X, local.Y
	}
	e.Begin("Comment")
	defer e.Commit()
	e.touchMeta()
	t.ID = e.Doc.NewID("thread")
	t.Messages = []model.Message{e.newMessage(text)}
	e.Doc.Comments = append(e.Doc.Comments, t)
	return t, nil
}

func (e *Editor) newMessage(text string) model.Message {
	text = strings.TrimSpace(text)
	return model.Message{ID: e.Doc.NewID("msg"), Author: e.Actor(), Text: text, Time: time.Now().UTC().Truncate(time.Second),
		Mentions: model.ParseMentions(text)}
}

// Reply adds a message to a thread; replying reopens a resolved thread.
func (e *Editor) Reply(threadID, text string) (*model.Message, error) {
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("a reply needs text")
	}
	if e.Doc.Thread(threadID) == nil {
		return nil, fmt.Errorf("comment thread %q not found", threadID)
	}
	e.Begin("Reply")
	defer e.Commit()
	e.touchMeta()
	t := e.Doc.Thread(threadID)
	m := e.newMessage(text)
	t.Messages = append(t.Messages, m)
	t.Resolved, t.ResolvedBy = false, nil
	return &m, nil
}

// ResolveComment marks a thread resolved, or open again.
func (e *Editor) ResolveComment(threadID string, resolved bool) error {
	if e.Doc.Thread(threadID) == nil {
		return fmt.Errorf("comment thread %q not found", threadID)
	}
	e.Do("Resolve comment", func() {
		e.touchMeta()
		t := e.Doc.Thread(threadID)
		t.Resolved, t.ResolvedBy = resolved, nil
		if resolved {
			a := e.Actor()
			t.ResolvedBy = &a
		}
	})
	return nil
}

// DeleteComment removes a thread.
func (e *Editor) DeleteComment(threadID string) {
	e.Do("Delete comment", func() {
		e.touchMeta()
		out := e.Doc.Comments[:0:0]
		for _, t := range e.Doc.Comments {
			if t.ID != threadID {
				out = append(out, t)
			}
		}
		e.Doc.Comments = out
	})
}

// MoveComment repins a thread at a page point.
func (e *Editor) MoveComment(threadID string, at geom.Vec) {
	e.Do("Move comment", func() {
		e.touchMeta()
		t := e.Doc.Thread(threadID)
		if t == nil {
			return
		}
		if n := e.Doc.Node(t.NodeID); n != nil {
			at = n.WorldTransform().Invert().Apply(at)
		}
		t.X, t.Y = at.X, at.Y
	})
}

// CommentPosition is where a thread's pin sits on its page.
func (e *Editor) CommentPosition(t *model.Thread) geom.Vec {
	p := geom.Vec{X: t.X, Y: t.Y}
	if n := e.Doc.Node(t.NodeID); n != nil {
		return n.WorldTransform().Apply(p)
	}
	return p
}

// RenameDocument renames the document, undoably.
func (e *Editor) RenameDocument(name string) {
	if name == "" || name == e.Doc.Name {
		return
	}
	e.Do("Rename document", func() {
		e.touchMeta()
		e.Doc.Name = name
	})
}
