package editor

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"designtool/internal/model"
)

// versionBody is what a version stores.
type versionBody struct {
	Pages       []*model.Page               `json:"pages"`
	Collections []*model.VariableCollection `json:"variableCollections,omitempty"`
	Variables   []*model.Variable           `json:"variables,omitempty"`
	Styles      []*model.Style              `json:"styles,omitempty"`
}

// SaveVersion records the document as it is now under name.
func (e *Editor) SaveVersion(name string) (*model.Version, error) {
	if name == "" {
		name = time.Now().Format("Jan 2, 15:04")
	}
	data, err := encodeVersion(e.Doc)
	if err != nil {
		return nil, err
	}
	v := &model.Version{ID: e.Doc.NewID("version"), Name: name, Author: e.Actor(), Created: time.Now().UTC(), Data: data}
	e.Begin("Save version")
	defer e.Commit()
	e.touchMeta()
	e.Doc.Versions = append(e.Doc.Versions, v)
	return v, nil
}

// RenameVersion changes a version's name.
func (e *Editor) RenameVersion(id, name string) error {
	i := e.versionIndex(id)
	if i < 0 {
		return fmt.Errorf("no version %q", id)
	}
	e.Begin("Rename version")
	defer e.Commit()
	e.touchMeta()
	v := *e.Doc.Versions[i]
	v.Name = name
	list := append([]*model.Version(nil), e.Doc.Versions...)
	list[i] = &v
	e.Doc.Versions = list
	return nil
}

// DeleteVersion forgets a version.
func (e *Editor) DeleteVersion(id string) error {
	i := e.versionIndex(id)
	if i < 0 {
		return fmt.Errorf("no version %q", id)
	}
	e.Begin("Delete version")
	defer e.Commit()
	e.touchMeta()
	list := append([]*model.Version(nil), e.Doc.Versions...)
	e.Doc.Versions = append(list[:i], list[i+1:]...)
	return nil
}

// RestoreVersion brings the pages, variables and styles back to how
// they were in a version, as one undoable change. The current state is
// saved as a version first, so restoring never loses work. Comments
// stay as they are.
func (e *Editor) RestoreVersion(id string) error {
	v := e.Doc.Version(id)
	if v == nil {
		return fmt.Errorf("no version %q", id)
	}
	body, err := decodeVersion(v.Data)
	if err != nil {
		return err
	}
	e.Begin("Restore " + v.Name)
	defer e.Commit()
	if _, err := e.SaveVersion("Before restoring “" + v.Name + "”"); err != nil {
		return err
	}
	e.touchMeta()
	e.restorePages(body.Pages)
	e.Doc.Collections, e.Doc.Variables, e.Doc.Styles = body.Collections, body.Variables, body.Styles
	e.Doc.Reindex()
	e.pruneSelection()
	return nil
}

// restorePages makes the live pages match saved ones, reusing live
// pages and layers with the same IDs so the change syncs as edits.
func (e *Editor) restorePages(saved []*model.Page) {
	// Layers the version doesn't have go away with their old parents.
	keep := map[string]bool{}
	model.WalkAll(allChildren(saved), func(n *model.Node) bool { keep[n.ID] = true; return true })
	for _, p := range e.Doc.Pages {
		model.WalkAll(p.Children, func(n *model.Node) bool {
			if !keep[n.ID] {
				e.touch(n)
			}
			return true
		})
	}
	var pages []*model.Page
	for _, sp := range saved {
		p := e.Doc.Page(sp.ID)
		if p == nil {
			p = &model.Page{ID: sp.ID}
		} else {
			e.touchPage(p)
		}
		p.Name, p.Background, p.FlowStarts, p.Guides = sp.Name, sp.Background, sp.FlowStarts, sp.Guides
		e.touchKids(p)
		p.Children = e.restoreNodes(sp.Children, nil)
		pages = append(pages, p)
	}
	e.Doc.Pages = pages
	for _, p := range pages {
		model.LinkParents(p.Children)
	}
}

// restoreNodes returns live layers matching saved ones under parent.
func (e *Editor) restoreNodes(saved []*model.Node, parent *model.Node) []*model.Node {
	out := make([]*model.Node, 0, len(saved))
	for _, s := range saved {
		n := e.Doc.Node(s.ID)
		if n != nil && n.Type == s.Type {
			e.touch(n)
			if len(n.Children) > 0 || len(s.Children) > 0 {
				e.touchKids(n)
			}
			*n = *s.CloneShallow()
		} else {
			n = s.CloneShallow()
			e.touchCreated(n)
		}
		n.SetParent(parent)
		n.Children = e.restoreNodes(s.Children, n)
		out = append(out, n)
	}
	return out
}

func allChildren(pages []*model.Page) []*model.Node {
	var out []*model.Node
	for _, p := range pages {
		out = append(out, p.Children...)
	}
	return out
}

func (e *Editor) versionIndex(id string) int {
	for i, v := range e.Doc.Versions {
		if v.ID == id {
			return i
		}
	}
	return -1
}

// VersionPreview decodes a version's pages for display.
func VersionPreview(v *model.Version) ([]*model.Page, error) {
	b, err := decodeVersion(v.Data)
	if err != nil {
		return nil, err
	}
	for _, p := range b.Pages {
		model.LinkParents(p.Children)
	}
	return b.Pages, nil
}

func encodeVersion(d *model.Document) ([]byte, error) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if err := json.NewEncoder(zw).Encode(versionBody{Pages: d.Pages, Collections: d.Collections, Variables: d.Variables, Styles: d.Styles}); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func decodeVersion(data []byte) (*versionBody, error) {
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("version data: %w", err)
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		return nil, fmt.Errorf("version data: %w", err)
	}
	var b versionBody
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("version data: %w", err)
	}
	return &b, nil
}
