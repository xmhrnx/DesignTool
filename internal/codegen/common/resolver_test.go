package common

import (
	"strings"
	"testing"

	"designtool/internal/codegen/common/testdoc"
	"designtool/internal/model"
)

func TestResolve(t *testing.T) {
	doc, _ := testdoc.New()
	r := NewResolver(doc)
	tests := []struct {
		id    string
		root  bool
		check func(s Style) string
	}{
		{testdoc.CardID, true, func(s Style) string {
			switch {
			case s.Position != PosRoot || s.Flex == nil || !s.Flex.Column:
				return "want a root column flex container"
			case s.Flex.Gap != 16 || s.Flex.GapVar != testdoc.GapVarID:
				return "gap should resolve the bound variable in the Dark mode"
			case !s.Clip || len(s.Modes) != 1 || s.Modes[0] != "Dark":
				return "want clipping and the Dark mode"
			case s.Border == nil || s.Border.Align != model.StrokeInside || s.Border.Width != 1:
				return "want a 1px inside border"
			}
			return ""
		}},
		{testdoc.TitleID, false, func(s Style) string {
			if s.Text == nil || s.Text.Size != 24 || s.Width.Mode != model.SizingHug || s.Position != PosFlow {
				return "want hugging 24px flow text"
			}
			return ""
		}},
		{testdoc.HeroID, false, func(s Style) string {
			switch {
			case !s.Stretch || s.Grow:
				return "FILL across a column should stretch, not grow"
			case len(s.Backgrounds) != 1 || s.Backgrounds[0].Kind != BgLinear:
				return "want one linear gradient"
			case len(s.Shadows) != 1 || s.Shadows[0].Spread != 2:
				return "want the drop shadow"
			}
			return ""
		}},
		{testdoc.InstanceID, false, func(s Style) string {
			bg := s.Backgrounds
			if len(bg) != 1 || bg[0].ColorVar != testdoc.BrandVarID || bg[0].Color.Hex() != "#99bbff" {
				return "fill should be bound to the brand variable in Dark mode"
			}
			return ""
		}},
		{testdoc.BadgeID, false, func(s Style) string {
			if s.Position != PosAbsolute || s.X != 260 || s.Rotation != 15 || s.ParentPadding[0] != 24 {
				return "want an absolute, rotated badge"
			}
			if len(s.Backgrounds) != 1 || !strings.HasPrefix(s.Backgrounds[0].ImageURI, "data:image/png;base64,") {
				return "want a PNG data URI"
			}
			return ""
		}},
	}
	for _, tt := range tests {
		s, err := r.Resolve(doc.Node(tt.id), tt.root)
		if err != nil {
			t.Fatalf("%s: %v", tt.id, err)
		}
		if msg := tt.check(s); msg != "" {
			t.Errorf("%s: %s: %+v", tt.id, msg, s)
		}
	}
}

func TestResolveErrors(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(n *model.Node)
	}{
		{"missing variable", func(n *model.Node) { n.Bindings[model.BindGap] = "var:nope" }},
		{"wrong type", func(n *model.Node) { n.Bindings[model.BindGap] = testdoc.BrandVarID }},
		{"missing image", func(n *model.Node) { n.Fills = []model.Paint{{Type: model.PaintImage, ImageRef: "gone"}} }},
		{"bad vector", func(n *model.Node) { n.Type, n.PathData = model.TypeVector, "M0 0 L" }},
	}
	for _, tt := range tests {
		doc, _ := testdoc.New()
		n := doc.Node(testdoc.CardID)
		tt.mutate(n)
		if _, err := NewBuilder(doc).Build(n, true); err == nil {
			t.Errorf("%s: want an error", tt.name)
		}
	}
}
