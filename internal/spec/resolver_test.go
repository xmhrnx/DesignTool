package spec

import (
	"strings"
	"testing"

	"designtool/internal/model"
)

func TestUnresolvedReference(t *testing.T) {
	for _, tt := range []struct {
		name  string
		layer Node
		want  string
	}{
		{"component", Node{Type: "instance", Component: "Button"}, `frame.children[0](instance): component "Button" not found`},
		{"variable", Node{Type: "rect", Bind: map[string]string{"fill": "Primary"}}, `frame.children[0](rect): variable "Primary" not found`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Build(Node{Type: "frame", Children: []Node{tt.layer}}, nil)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %s", err, tt.want)
			}
		})
	}
}

func TestInstancePropsAreIndependent(t *testing.T) {
	d := model.NewDocument("Test")
	d.Pages[0].Children = []*model.Node{{Type: model.TypeComponent, ID: "node:1", Name: "Button"}}
	d.Reindex()
	s := Node{Type: "instance", Component: "Button", Props: map[string]string{"label": "Save"}}
	n, err := Build(s, DocResolver{Doc: d})
	if err != nil {
		t.Fatal(err)
	}
	n.PropValues["label"] = "Close"
	if s.Props["label"] != "Save" {
		t.Fatal("editing instance also changed its source spec")
	}
	described := Describe(n, 0)
	described.Props["label"] = "Cancel"
	if n.PropValues["label"] != "Close" {
		t.Fatal("editing spec also changed its source instance")
	}
}
