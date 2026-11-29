package agent

import (
	"time"

	"designtool/internal/editor"
)

type versionArgs struct {
	Name string `json:"name,omitempty" description:"what the version is, e.g. 'Before the nav redesign'; the date when empty"`
}

type versionIDArgs struct {
	ID string `json:"id" description:"version ID from list_versions"`
}

// versionInfo is a version without its data.
type versionInfo struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Author  string    `json:"author,omitempty"`
	Created time.Time `json:"created"`
}

func (t *tools) versionTools() {
	add(t, "save_version", "Saves a named version of the document in the file, to come back to later (do this before large changes).",
		func(e *editor.Editor, in versionArgs) (any, error) {
			v, err := e.SaveVersion(in.Name)
			if err != nil {
				return nil, err
			}
			return versionInfo{v.ID, v.Name, v.Author.Name, v.Created}, nil
		})
	add(t, "list_versions", "Lists the saved versions, newest last.", func(e *editor.Editor, _ struct{}) (any, error) {
		out := []versionInfo{}
		for _, v := range e.Doc.Versions {
			out = append(out, versionInfo{v.ID, v.Name, v.Author.Name, v.Created})
		}
		return out, nil
	})
	add(t, "restore_version", "Restores the pages, variables and styles of a version (the current state is saved as a version first; undo reverses it).",
		func(e *editor.Editor, in versionIDArgs) (any, error) {
			if err := e.RestoreVersion(in.ID); err != nil {
				return nil, err
			}
			return "restored", nil
		})
}
