package agent

import (
	"os"
	"path/filepath"

	"designtool/internal/codegen"
)

// writeFiles writes generated files into dir and lists them.
func writeFiles(dir string, out codegen.Output) (any, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var written []string
	for _, f := range out.Files {
		p := filepath.Join(dir, filepath.Base(f.Name))
		if err := os.WriteFile(p, []byte(f.Content), 0o644); err != nil {
			return nil, err
		}
		written = append(written, p)
	}
	return map[string]any{"written": written}, nil
}
