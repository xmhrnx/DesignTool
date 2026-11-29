package wireframe

import (
	"testing"

	"designtool/internal/model"
	"designtool/internal/spec"
)

func TestEveryBlockAndTemplateBuilds(t *testing.T) {
	r := spec.DocResolver{Doc: model.NewDocument("x")}
	for _, b := range Blocks() {
		if _, err := spec.Build(b.Build(), r); err != nil {
			t.Errorf("block %s: %v", b.Key, err)
		}
	}
	for _, tp := range Templates() {
		if _, err := spec.Build(tp.Build(), r); err != nil {
			t.Errorf("template %s: %v", tp.Key, err)
		}
	}
}
