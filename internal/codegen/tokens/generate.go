package tokens

import (
	"bytes"
	"encoding/json"
	"errors"

	"designtool/internal/model"
)

// Generate writes the document's variables, grouped by collection, and
// its shared styles under "styles", as a design tokens JSON file.
func Generate(doc *model.Document, opts Options) (string, error) {
	if doc == nil {
		return "", errors.New("tokens: no document")
	}
	root := newGroup()
	if err := addVariables(root, doc, opts.Mode); err != nil {
		return "", err
	}
	if !opts.NoStyles {
		if err := addStyles(root, doc); err != nil {
			return "", err
		}
	}
	raw, err := json.Marshal(root)
	if err != nil {
		return "", err
	}
	indent := opts.Indent
	if indent == "" {
		indent = "  "
	}
	var out bytes.Buffer
	if err := json.Indent(&out, raw, "", indent); err != nil {
		return "", err
	}
	out.WriteByte('\n')
	return out.String(), nil
}
