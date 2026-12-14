package agent

import (
	"context"
	"encoding/json"
	"testing"

	"designtool/internal/editor"
	"designtool/internal/model"
)

func TestToolSnapshotsResultWhileHoldingEditor(t *testing.T) {
	e := editor.New(model.NewDocument("Test"))
	style := &model.Style{ID: "style:1", Name: "Initial"}
	e.Doc.Styles = []*model.Style{style}
	host := &Host{Editor: e, Run: func(_ context.Context, fn func()) error {
		fn()
		// Simulate an edit immediately after the tool gives up the editor.
		style.Name = "Updated"
		return nil
	}}
	for _, tool := range Tools(host) {
		if tool.Name != "list_styles" {
			continue
		}
		res, err := tool.Handler(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		var styles []model.Style
		if err := json.Unmarshal([]byte(res.Content[0].Text), &styles); err != nil {
			t.Fatal(err)
		}
		if len(styles) != 1 || styles[0].Name != "Initial" {
			t.Fatalf("reply included a later edit: %+v", styles)
		}
		return
	}
	t.Fatal("missing list_styles tool")
}
