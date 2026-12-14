package dialogs

import (
	"math"
	"strings"
	"testing"

	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/ui/session"
)

func TestExportChoices(t *testing.T) {
	d := NewExport(session.New(editor.New(model.NewDocument("Example"))))
	labels := d.format.Options()
	if len(labels) != len(exportFormats) {
		t.Fatalf("got %d format labels for %d exporters", len(labels), len(exportFormats))
	}
	for i, label := range labels {
		if !strings.EqualFold(label, exportFormats[i]) {
			t.Errorf("label %q targets %q", label, exportFormats[i])
		}
	}
	if got := d.scale.Options()[d.scale.Selected()]; got != "2×" {
		t.Errorf("initial PNG scale = %s, want 2×", got)
	}
}

func TestVersionNameSurvivesFailedSave(t *testing.T) {
	doc := model.NewDocument("Example")
	d := NewVersions(session.New(editor.New(doc)))
	d.name.SetText("Draft")
	doc.Pages[0].Guides = []model.Guide{{At: math.NaN()}}
	d.saveNow()
	if len(doc.Versions) != 0 || d.name.Text() != "Draft" {
		t.Fatal("failed save must retain the name without creating a version")
	}
	doc.Pages[0].Guides = nil
	d.saveNow()
	if len(doc.Versions) != 1 || doc.Versions[0].Name != "Draft" || d.name.Text() != "" {
		t.Fatal("retry must save the original name and clear the field")
	}
}

func TestVariableNeedsMode(t *testing.T) {
	doc := model.NewDocument("Example")
	doc.Collections = []*model.VariableCollection{{ID: "collection", Name: "Imported"}}
	s := session.New(editor.New(doc))
	d := NewVariables(s)
	d.varName.SetText("accent")
	d.addVariable()
	if len(doc.Variables) != 0 || d.varName.Text() != "accent" {
		t.Fatal("missing mode should leave variable uncommitted")
	}
	if _, err := s.Editor.AddMode("collection", "Light"); err != nil {
		t.Fatal(err)
	}
	d.addVariable()
	if len(doc.Variables) != 1 || doc.Variables[0].Name != "accent" {
		t.Fatal("retry failed after adding a mode")
	}
}
