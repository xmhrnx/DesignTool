package codegen

import (
	"testing"

	"designtool/internal/codegen/common/testdoc"
)

func TestExport(t *testing.T) {
	doc, nodes := testdoc.New()
	tests := []struct {
		format Format
		files  []string
	}{
		{FormatHTML, []string{"index.html", "styles.css"}},
		{FormatCSS, []string{"styles.css"}},
		{FormatReact, []string{"Card.tsx", "Card.css"}},
		{FormatGiode, []string{"ui.go"}},
		{FormatSVG, []string{"card.svg"}},
		{FormatTokens, []string{"tokens.json"}},
	}
	for _, tt := range tests {
		out, err := Export(doc, nodes, tt.format, Options{})
		if err != nil {
			t.Fatalf("%s: %v", tt.format, err)
		}
		if out.Primary == "" {
			t.Errorf("%s: empty primary", tt.format)
		}
		if len(out.Files) != len(tt.files) {
			t.Fatalf("%s: %d files, want %v", tt.format, len(out.Files), tt.files)
		}
		for i, f := range out.Files {
			if f.Name != tt.files[i] || f.Content == "" {
				t.Errorf("%s: file %d = %q (%d bytes), want %q", tt.format, i, f.Name, len(f.Content), tt.files[i])
			}
		}
	}
	if _, err := Export(doc, nodes, "pdf", Options{}); err == nil {
		t.Error("unknown format: want an error")
	}
	if _, err := Export(doc, nil, FormatSVG, Options{}); err == nil {
		t.Error("no nodes: want an error")
	}
}
