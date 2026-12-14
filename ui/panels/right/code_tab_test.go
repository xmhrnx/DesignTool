package right

import (
	"slices"
	"strings"
	"testing"

	"designtool/internal/codegen"
	"designtool/internal/editor"
	"designtool/internal/model"
	"designtool/ui/session"
)

func TestCodeTabSwitchDocument(t *testing.T) {
	document := func(styleName string) *model.Document {
		d := model.NewDocument("Example")
		d.Styles = []*model.Style{{ID: "style:1", Name: styleName, Type: model.StyleText, Text: &model.TextStyle{}}}
		return d
	}
	e := editor.New(document("First"))
	e.Doc.Bump() // Replace also bumps a newly loaded document to revision one.
	tab := NewCodeTab(&session.Session{Editor: e})
	tab.format.SetSelected(slices.Index(codeFormats, codegen.FormatTokens))
	tab.generate()
	if !strings.Contains(tab.cache.text, "First") {
		t.Fatalf("first export %q, err %v", tab.cache.text, tab.cache.err)
	}
	e.Replace(document("Second"), "")
	tab.generate()
	if !strings.Contains(tab.cache.text, "Second") {
		t.Fatalf("second export %q, err %v", tab.cache.text, tab.cache.err)
	}
}
