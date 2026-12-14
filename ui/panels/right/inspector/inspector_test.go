package inspector

import (
	"testing"

	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/ui/commands"
	"designtool/ui/session"
)

// Only selection changes are exercised here. No window commands are invoked.
type testHost struct{ commands.Host }

func TestInspectorFollowsSelection(t *testing.T) {
	e := editor.New(model.NewDocument("Inspector"))
	s := session.New(e)
	panel := New(s, commands.Build(s, testHost{}), Hooks{})
	if panel.content() == nil {
		t.Fatal("missing page inspector")
	}
	frame := editor.NewNode(model.TypeFrame)
	frame.Layout = &model.AutoLayout{Mode: model.LayoutGridMode, Columns: 2}
	frame.LayoutGrids = []model.LayoutGrid{{Kind: model.GridSquare, Size: 8}}
	if _, err := e.Insert(nil, -1, frame); err != nil {
		t.Fatal(err)
	}
	e.Select(frame.ID)
	panel.content()
	if got := panel.layout.dir.Selected(); got != 2 {
		t.Fatalf("layout index = %d, want grid", got)
	}
	label := editor.NewNode(model.TypeText)
	label.Text.Style.Align = model.TextCenter
	if _, err := e.Insert(frame, -1, label); err != nil {
		t.Fatal(err)
	}
	e.Select(label.ID)
	panel.content()
	if got := panel.text.align.Selected(); got != 1 {
		t.Fatalf("alignment index = %d, want center", got)
	}
}
