package ui

import (
	"testing"

	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/ui/canvas/tools"
	"designtool/ui/session"
)

func TestDesignCommands(t *testing.T) {
	d := model.NewDocument("Commands")
	a := &model.Node{ID: "a", Type: model.TypeRectangle, Fills: []model.Paint{model.SolidHex("#fea000")}}
	b := &model.Node{ID: "b", Type: model.TypeRectangle}
	d.Pages[0].Children = []*model.Node{a, b}
	d.Reindex()
	e := editor.New(d)
	r := newRoot(session.New(e), nil, "")
	keys := map[string]string{"Mod+F": "edit.findLayers", "Mod+Shift+C": "edit.copyStyle", "Mod+Shift+V": "edit.pasteStyle", "I": "tool.eyedropper"}
	for _, cmd := range r.reg.All() {
		if id, ok := keys[cmd.Shortcut]; ok && id != cmd.ID {
			t.Fatalf("%s conflicts with %s", cmd.ID, id)
		}
	}
	for key, id := range keys {
		if cmd := r.reg.Get(id); cmd == nil || cmd.Shortcut != key {
			t.Fatalf("missing %s for %s", key, id)
		}
	}
	r.showLeft = false
	r.reg.Exec("edit.findLayers")
	if !r.showLeft {
		t.Fatal("search didn't open the layers panel")
	}
	e.Select(a.ID)
	r.reg.Exec("edit.copyStyle")
	e.Select(b.ID)
	r.reg.Exec("edit.pasteStyle")
	if len(b.Fills) != 1 || b.Fills[0].Color != a.Fills[0].Color {
		t.Fatal("style did not reach selection")
	}
	r.reg.Exec("tool.eyedropper")
	if r.s.Canvas.Tool() != tools.Eyedropper {
		t.Fatal("eyedropper not selected")
	}
}
