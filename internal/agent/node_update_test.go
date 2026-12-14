package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/internal/spec"
)

func callUpdate(t *testing.T, e *editor.Editor, id, fields string) error {
	t.Helper()
	host := &Host{Editor: e, Run: func(_ context.Context, fn func()) error {
		fn()
		return nil
	}}
	args := json.RawMessage(fmt.Sprintf(`{"id": %q, "spec": %s}`, id, fields))
	for _, tool := range Tools(host) {
		if tool.Name == "update" {
			r, err := tool.Handler(t.Context(), args)
			if err != nil {
				t.Fatal(err)
			}
			if r.IsError {
				return fmt.Errorf("update failed: %s", r.Content[0].Text)
			}
			return nil
		}
	}
	t.Fatal("missing update tool")
	return nil
}

func TestUpdateKeepsExplicitZeroValues(t *testing.T) {
	e := editor.New(model.NewDocument("Test"))
	n, err := e.InsertSpec(nil, -1, spec.Node{
		Type: "text", X: 12, Y: 15, Hidden: true, Text: "Hello", Italic: true, FontSize: 24,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := callUpdate(t, e, n.ID, `{"x":0,"hidden":false,"opacity":0,"text":"","italic":false,"width":150}`); err != nil {
		t.Fatal(err)
	}
	if n.X != 0 || n.Hidden || n.EffectiveOpacity() != 0 || n.Text.Characters != "" || n.Text.Style.Italic {
		t.Fatalf("failed to clear explicit fields: %+v, text: %+v", n, n.Text)
	}
	if n.Y != 15 || n.Text.Style.FontSize != 24 {
		t.Fatalf("untouched fields changed: y %v, font size %v", n.Y, n.Text.Style.FontSize)
	}
	if n.W != 150 || n.LayoutChild.SizingH != model.SizingFixed || n.Text.AutoResize != model.TextAutoHeight {
		t.Fatalf("wrong sizing: width %v, %+v, text: %+v", n.W, n.LayoutChild, n.Text)
	}
}

func TestUpdateLayoutSizing(t *testing.T) {
	e := editor.New(model.NewDocument("Test"))
	n, err := e.InsertSpec(nil, -1, spec.Node{
		Type: "frame", Layout: "row", Width: 300, Height: 200,
		Children: []spec.Node{{Type: "rect", Width: 50, Height: 50}},
	})
	if err != nil {
		t.Fatal(err)
	}
	child := n.Children[0]
	if err := callUpdate(t, e, child.ID, `{"grow":true,"height":"fill"}`); err != nil {
		t.Fatal(err)
	}
	if child.LayoutChild.SizingH != model.SizingFill || child.LayoutChild.SizingV != model.SizingFill {
		t.Fatalf("grow and fill did not apply: %+v", child.LayoutChild)
	}
	if err := callUpdate(t, e, child.ID, `{"grow":false}`); err != nil {
		t.Fatal(err)
	}
	if child.LayoutChild.SizingH != model.SizingFixed || child.LayoutChild.SizingV != model.SizingFill {
		t.Fatalf("expected to disable horizontal grow: %+v", child.LayoutChild)
	}
}

func TestUpdateRejectsInvalidFieldsBeforeEditing(t *testing.T) {
	e := editor.New(model.NewDocument("Test"))
	n, err := e.InsertSpec(nil, -1, spec.Node{Type: "rect", Name: "Original"})
	if err != nil {
		t.Fatal(err)
	}
	for _, fields := range []string{`{"name":"Modified","typo":true}`, `{"name":"Modified","width":"NaN"}`, `{"name":"Modified","hidden":null}`} {
		if err := callUpdate(t, e, n.ID, fields); err == nil {
			t.Errorf("accepted %s", fields)
		}
		if n.Name != "Original" {
			t.Fatalf("partially applied %s", fields)
		}
	}
}
