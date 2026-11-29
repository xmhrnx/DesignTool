package spec

import (
	"encoding/json"
	"testing"

	"designtool/internal/model"
)

func TestGridSpec(t *testing.T) {
	var s Node
	if err := json.Unmarshal([]byte(`{"type":"frame","layout":"grid","columns":3,"gap":8}`), &s); err != nil {
		t.Fatal(err)
	}
	n, err := Build(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	l := n.Layout
	if l.Mode != model.LayoutGridMode || l.Columns != 3 || l.CounterGap != 8 {
		t.Fatalf("layout %+v", l)
	}
	d := Describe(n, 0)
	if d.Layout != "grid" || d.Columns != 3 {
		t.Fatalf("describe %+v", d)
	}
}
