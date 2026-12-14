package editor

import (
	"slices"
	"testing"

	"designtool/internal/model"
)

func TestSwitchVariant(t *testing.T) {
	e := newTestEditor()
	a, err := e.Insert(nil, -1, NewNode(model.TypeComponent))
	if err != nil {
		t.Fatal(err)
	}
	b, err := e.Insert(nil, -1, NewNode(model.TypeComponent))
	if err != nil {
		t.Fatal(err)
	}
	e.Select(a.ID, b.ID)
	if _, err := e.CombineAsVariants(); err != nil {
		t.Fatal(err)
	}
	inst, err := e.CreateInstance(a.ID, nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := e.VariantOptions(inst.ID)["Variant"]; !slices.Equal(got, []string{"2", "Default"}) {
		t.Fatalf("variant options = %v", got)
	}
	if err := e.SetVariant(inst.ID, "Variant", b.VariantProps["Variant"]); err != nil {
		t.Fatal(err)
	}
	if inst.ComponentID != b.ID {
		t.Fatalf("component = %q, want %q", inst.ComponentID, b.ID)
	}
}

func TestSwitchFromUnnamedVariant(t *testing.T) {
	e := newTestEditor()
	set, err := e.Insert(nil, -1, NewNode(model.TypeComponentSet))
	if err != nil {
		t.Fatal(err)
	}
	a, err := e.Insert(set, -1, NewNode(model.TypeComponent))
	if err != nil {
		t.Fatal(err)
	}
	b := NewNode(model.TypeComponent)
	b.VariantProps = map[string]string{"Mode": "Dark"}
	if _, err := e.Insert(set, -1, b); err != nil {
		t.Fatal(err)
	}
	inst, err := e.CreateInstance(a.ID, nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetVariant(inst.ID, "Mode", "Dark"); err != nil {
		t.Fatal(err)
	}
	if inst.ComponentID != b.ID || inst.SourceID != b.ID {
		t.Fatalf("expected both component and source to be %q, got %q, %q", b.ID, inst.ComponentID, inst.SourceID)
	}
}

func TestCombineVariantsDoesNotModifyOnFailure(t *testing.T) {
	e := newTestEditor()
	a, err := e.Insert(nil, -1, NewNode(model.TypeComponent))
	if err != nil {
		t.Fatal(err)
	}
	frame, err := e.Insert(nil, -1, NewNode(model.TypeFrame))
	if err != nil {
		t.Fatal(err)
	}
	b, err := e.Insert(frame, -1, NewNode(model.TypeComponent))
	if err != nil {
		t.Fatal(err)
	}
	e.Select(a.ID, b.ID)
	before := e.Changes()
	if _, err := e.CombineAsVariants(); err == nil {
		t.Fatal("expected different parents to prevent grouping")
	}
	if e.Changes() != before || len(a.VariantProps) != 0 || len(b.VariantProps) != 0 {
		t.Fatal("failed grouping left variant metadata behind")
	}
}
