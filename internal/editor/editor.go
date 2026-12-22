// Package editor owns a document and every change made to it: edits are
// grouped in undoable transactions, followed by variable bindings,
// instance syncing and auto layout. The UI and the AI tools both edit
// through it.
package editor

import (
	"sync"

	"designtool/internal/autolayout"
	"designtool/internal/model"
)

// Editor is the editing session of one document.
type Editor struct {
	Doc        *model.Document
	PageID     string
	Path       string // file the document was loaded from or saved to
	Dirty      bool
	Measurer   autolayout.Measurer
	selection  []string
	selected   map[string]bool // membership index for large selections
	history    history
	tx         *txn
	listeners  []func()
	clipboard  []*model.Node
	appearance *appearance
	me         model.Author
	actor      *model.Author
	commitMu   sync.Mutex
	commits    []*commitListener
	remote     []remoteChange // arrived during an open transaction
	last       Change         // the last change made here, for agents
	changes    uint64
	replaced   []func()
}

// New starts editing doc.
func New(doc *model.Document) *Editor {
	e := &Editor{Doc: doc, Measurer: autolayout.Approx{}}
	if len(doc.Pages) > 0 {
		e.PageID = doc.Pages[0].ID
	}
	e.history.limit = 200
	return e
}

// OnChange registers fn to run after every committed change, selection
// changes and page switches included.
func (e *Editor) OnChange(fn func()) { e.listeners = append(e.listeners, fn) }

func (e *Editor) notify() {
	for _, fn := range e.listeners {
		fn()
	}
}

// Page returns the page being edited.
func (e *Editor) Page() *model.Page {
	if p := e.Doc.Page(e.PageID); p != nil {
		return p
	}
	if len(e.Doc.Pages) > 0 {
		e.PageID = e.Doc.Pages[0].ID
		return e.Doc.Pages[0]
	}
	return nil
}

// Node finds a layer by ID.
func (e *Editor) Node(id string) *model.Node { return e.Doc.Node(id) }

// Replace swaps in another document, discarding open gestures,
// queued changes, history and selection for the previous document.
func (e *Editor) Replace(doc *model.Document, path string) {
	e.Doc, e.Path, e.Dirty = doc, path, false
	e.tx, e.remote, e.last = nil, nil, Change{}
	e.selection, e.selected = nil, nil
	e.appearance = nil
	e.history = history{limit: e.history.limit}
	e.PageID = ""
	e.Page()
	e.Doc.Bump()
	for _, fn := range e.replaced {
		fn()
	}
	e.notify()
}

// OnReplace registers fn to run after the document is swapped for
// another one.
func (e *Editor) OnReplace(fn func()) { e.replaced = append(e.replaced, fn) }
