package left

import (
	"slices"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"designtool/internal/model"
	"designtool/ui/session"
)

func TestLayerMatches(t *testing.T) {
	text := &model.Node{Type: model.TypeText, Name: "Heading", Text: &model.Text{Characters: "Try Étoile today"}}
	icon := &model.Node{Type: model.TypeVector, Name: "Étoile", Hidden: true}
	group := &model.Node{Type: model.TypeGroup, Name: "Container", Children: []*model.Node{text, icon}}
	p := &model.Page{Children: []*model.Node{group}}
	var m layerMatches
	check := func(q string, kind model.NodeType, want ...*model.Node) {
		t.Helper()
		if !m.update(p, q, kind) || !slices.Equal(m.results, want) {
			t.Fatalf("unexpected results for %q %s: %v", q, kind, m.results)
		}
		if m.update(p, q, kind) {
			t.Fatal("recomputed an unchanged query")
		}
	}
	check("", "", group, icon, text)
	check("  étoile ", "", icon, text)
	check("étoile", model.TypeText, text)
	text.Text.Characters = "Updated"
	text.Touch(1)
	p.Touch(1)
	check("étoile", model.TypeText)
	p = &model.Page{Children: []*model.Node{{Type: model.TypeText, Name: "Étoile"}}}
	p.Touch(1)
	check("étoile", model.TypeText, p.Children[0])
}

func TestLayerFinder(t *testing.T) {
	e := layerFixture(2)
	child := &model.Node{ID: "caption", Type: model.TypeText, Name: "Caption", Text: &model.Text{Characters: "Coffee beans"}}
	parent := e.Page().Children[1]
	parent.Type = model.TypeFrame
	parent.Children = []*model.Node{child}
	e.Doc.Reindex()
	p := New(session.New(e), nil)
	p.ShowTab(2)
	p.FindLayers()
	var w layerWindow
	w.frame(p.Layout)
	w.frame(p.Layout)
	f := p.search
	if !f.open || !f.field.Focused() || f.count() != 3 {
		t.Fatalf("focus %v, results %d", f.field.Focused(), f.count())
	}
	f.field.SetText("coffee")
	w.frame(p.Layout)
	if f.count() != 1 || e.SelectionCount() != 0 {
		t.Fatal("search should narrow results without changing selection")
	}
	w.r.Queue(key.Event{Name: key.NameDownArrow, State: key.Press})
	w.frame(p.Layout)
	w.frame(p.Layout)
	if e.FirstSelectedID() != "caption" {
		t.Fatalf("arrow preview selection %v", e.Selection())
	}
	w.r.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	w.frame(p.Layout)
	w.frame(p.Layout)
	if f.open || f.matches.page != nil || !p.Layers.tree.Expanded(parent.ID) || !e.IsSelected(child.ID) {
		t.Fatal("Enter should reveal the selected child, close and release the search index")
	}
	p.FindLayers()
	f.filter.SetSelected(slices.Index(model.AllNodeTypes, model.TypeFrame) + 1)
	w.frame(p.Layout)
	w.frame(p.Layout)
	if f.count() != 1 || f.matches.results[0] != parent {
		t.Fatal("type filter")
	}
	w.r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	w.frame(p.Layout)
	w.frame(p.Layout)
	if f.open || f.field.Text() != "" || f.filter.Selected() != 0 || !e.IsSelected(child.ID) {
		t.Fatal("Escape should close search and preserve selection")
	}
}

func TestDropOrderFollowsTree(t *testing.T) {
	e := layerFixture(2)
	parent := e.Page().Children[1]
	parent.Type = model.TypeGroup
	child := &model.Node{ID: "nested", Type: model.TypeRectangle}
	parent.Children = []*model.Node{child}
	e.Doc.Reindex()
	tree := NewLayersTree(&session.Session{Editor: e}, nil)
	var w layerWindow
	check := func(want ...*model.Node) {
		t.Helper()
		w.frame(tree.Layout)
		if len(tree.rows) != len(want) {
			t.Fatalf("got %d rows, want %d", len(tree.rows), len(want))
		}
		for i, n := range want {
			if tree.rows[i].n != n {
				t.Fatalf("wrong drop row %d", i)
			}
		}
	}
	sibling := e.Page().Children[0]
	check(parent, sibling)
	e.Select(child.ID, sibling.ID)
	check(parent, child, sibling)
	if e.SelectionCount() != 2 {
		t.Fatalf("tree reveal lost multiple selection: %v", e.Selection())
	}
	tree.tree.Expand(parent.ID, false)
	check(parent, sibling)
	slices.Reverse(e.Page().Children)
	e.Page().Touch(e.Doc.Bump())
	check(sibling, parent)
	tree.tree.Expand(parent.ID, true)
	check(sibling, parent, child)
	tree.tree.Expand(parent.ID, false)
	check(sibling, parent)
	e.Select()
	parent.Children = nil
	parent.Touch(e.Doc.Bump())
	e.Page().Touch(e.Doc.Rev())
	e.Doc.Reindex()
	check(sibling, parent)
	if len(tree.cache.rows[1].(*layerNode).kids.rows) != 0 {
		t.Fatal("retained children of collapsed layer")
	}
	e.Replace(model.NewDocument("empty"), "")
	if tree.page != nil || len(tree.rows) != 0 || len(tree.cache.rows) != 0 {
		t.Fatal("retained previous document")
	}
	check()
}

func TestLayerMatchClick(t *testing.T) {
	e := layerFixture(2)
	f := newLayerSearch(session.New(e))
	f.open = true
	var w layerWindow
	w.frame(f.Layout)
	w.frame(f.Layout)
	pos := f32.Pt(80, 86)
	w.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: pos})
	w.r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Position: pos, Buttons: pointer.ButtonPrimary})
	w.frame(f.Layout)
	w.r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: pos})
	w.frame(f.Layout)
	w.frame(f.Layout)
	if !f.open || e.FirstSelectedID() != e.Page().Children[1].ID {
		t.Fatalf("click should preview top result, selected %v", e.Selection())
	}
}
