package inspector

import (
	"testing"

	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/ui/session"
)

func selectedComponent(t *testing.T) (*componentSection, *model.Node) {
	t.Helper()
	e := editor.New(model.NewDocument("Components"))
	comp, err := e.Insert(nil, -1, editor.NewNode(model.TypeComponent))
	if err != nil {
		t.Fatal(err)
	}
	e.Select(comp.ID)
	return &componentSection{c: ctx{s: session.New(e)}}, comp
}

func TestExposeTextsRepeatedNames(t *testing.T) {
	s, comp := selectedComponent(t)
	for range 10 {
		if _, err := s.c.ed().Insert(comp, -1, editor.NewNode(model.TypeText)); err != nil {
			t.Fatal(err)
		}
	}
	s.exposeTexts()
	s.exposeTexts()
	if got := len(comp.ComponentDefs); got != 10 {
		t.Fatalf("got %d definitions, want 10", got)
	}
	if got := comp.Children[9].PropRefs["characters"]; got != "Text 10" {
		t.Fatalf("last property = %q, want Text 10", got)
	}
}

func TestAddVariantCanSelectThirdOption(t *testing.T) {
	s, comp := selectedComponent(t)
	e := s.c.ed()
	s.addVariant()
	e.Select(comp.ID)
	s.addVariant()
	third := s.c.first()
	if third == nil || third.VariantProps["Variant"] != "Variant 3" {
		t.Fatal("expected a distinct third variant")
	}
	inst, err := e.CreateInstance(comp.ID, nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetVariant(inst.ID, "Variant", "Variant 3"); err != nil {
		t.Fatal(err)
	}
	if inst.ComponentID != third.ID {
		t.Fatalf("component = %q, want %q", inst.ComponentID, third.ID)
	}
}

func TestNextVariantKeepsOtherProperties(t *testing.T) {
	comp := &model.Node{VariantProps: map[string]string{"Color": "Red", "Size": "Small"}}
	props := nextVariant(comp)
	if props["Size"] != "Small" || props["Color"] != "Variant 2" || comp.VariantProps["Color"] != "Red" {
		t.Fatalf("copy = %v, source = %v", props, comp.VariantProps)
	}
}
