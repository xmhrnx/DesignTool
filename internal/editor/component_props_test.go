package editor

import (
	"testing"

	"designtool/internal/model"
)

func TestComponentPropertyAndDetach(t *testing.T) {
	e := newTestEditor()
	comp, err := e.Insert(nil, -1, NewNode(model.TypeComponent))
	if err != nil {
		t.Fatal(err)
	}
	text, err := e.Insert(comp, -1, NewNode(model.TypeText))
	if err != nil {
		t.Fatal(err)
	}
	def := model.ComponentPropDef{Name: "Label", Type: model.PropText, Default: "OK"}
	if err := e.AddComponentProp(comp.ID, def, text.ID, "characters"); err != nil {
		t.Fatal(err)
	}
	inst, err := e.CreateInstance(comp.ID, nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := inst.Children[0].Text.Characters; got != "OK" {
		t.Fatalf("label = %q, want default", got)
	}
	e.SetInstanceProp(inst.ID, "Label", "Save")
	if got := inst.Children[0].Text.Characters; got != "Save" {
		t.Fatalf("label = %q, want Save", got)
	}
	e.Detach(inst.ID)
	if inst.Type != model.TypeFrame || inst.ComponentID != "" || inst.Children[0].SourceID != "" {
		t.Fatal("detached frame still linked to component")
	}
}
