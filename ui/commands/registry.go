// Package commands is the list of everything the app can do, with
// labels and keyboard shortcuts. Menus, shortcuts and the command
// palette are all built from it.
package commands

import (
	"github.com/xmhrnx/giode/v2"

	"designtool/ui/session"
)

// Command is one action.
type Command struct {
	ID       string
	Label    string
	Group    string
	Shortcut string // giode spec, "Mod+Shift+K"
	Icon     string
	Run      func()
	Enabled  func() bool
	Checked  func() bool
}

// Host is what commands need beyond the session: files and dialogs.
type Host interface {
	NewDocument()
	Open()
	Save(as bool)
	Import()
	Export()
	ShowVariables()
	ShowPalette()
	ShowShortcuts()
	ShowAbout()
	ShowSettings()
	FindLayers()
	ToggleLeftPanel()
	ToggleRightPanel()
	CopyToSystem(data []byte)
	PasteFromSystem()
	OpenRecent(path string)
	ShowShare()
	ShowVersions()
	ShowComments()
	Present()
}

// Registry holds the commands in menu order.
type Registry struct {
	list []*Command
	byID map[string]*Command
	s    *session.Session
	h    Host
	keys []giode.KeyShortcut
}

// Build registers every command.
func Build(s *session.Session, h Host) *Registry {
	r := &Registry{byID: map[string]*Command{}, s: s, h: h}
	r.fileCommands()
	r.editCommands()
	r.viewCommands()
	r.toolCommands()
	r.insertCommands()
	r.arrangeCommands()
	r.helpCommands()
	return r
}

func (r *Registry) add(c *Command) {
	r.list = append(r.list, c)
	r.byID[c.ID] = c
}

// Get returns a command by ID.
func (r *Registry) Get(id string) *Command { return r.byID[id] }

// All returns every command.
func (r *Registry) All() []*Command { return r.list }

// Group returns the commands of one menu group.
func (r *Registry) Group(g string) []*Command {
	var out []*Command
	for _, c := range r.list {
		if c.Group == g {
			out = append(out, c)
		}
	}
	return out
}

// Exec runs a command if it's enabled.
func (r *Registry) Exec(id string) {
	if c := r.byID[id]; c != nil && c.Allowed() {
		c.Run()
	}
}

// Allowed reports whether the command can run now.
func (c *Command) Allowed() bool { return c.Enabled == nil || c.Enabled() }

// Shortcuts registers the keyboard shortcuts; call it from the view
// every frame. Shortcuts that would fight a text field are skipped
// while one has focus.
func (r *Registry) Shortcuts() {
	if r.keys != nil {
		giode.Shortcuts(r.keys...)
		return
	}
	var list []giode.KeyShortcut
	for _, c := range r.list {
		if c.Shortcut == "" {
			continue
		}
		cmd := c
		list = append(list, giode.Shortcut(c.Shortcut, func() {
			if cmd.Allowed() {
				cmd.Run()
			}
		}))
	}
	r.keys = list
	giode.Shortcuts(list...)
}

// hasSelection is an Enabled check.
func (r *Registry) hasSelection() bool { return r.s.Editor.SelectionCount() > 0 }

func (r *Registry) hasMany() bool { return r.s.Editor.SelectionCount() > 1 }

// OpenRecent opens a recent file through the host.
func (r *Registry) OpenRecent(path string) { r.h.OpenRecent(path) }
