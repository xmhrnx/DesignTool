package spec

import (
	"encoding/json"
	"testing"

	"designtool/internal/model"
)

func TestBuildCard(t *testing.T) {
	src := `{"type":"frame","name":"Card","width":320,"layout":"column","gap":12,"padding":[16,20],
	  "fill":"#ffffff","radius":12,"shadow":"md","children":[
	    {"type":"text","text":"Title","fontSize":20,"fontWeight":"bold"},
	    {"type":"rect","width":"fill","height":120,"fill":{"type":"linear","angle":90,"stops":["#f00","#00f"]}}]}`
	var s Node
	if err := json.Unmarshal([]byte(src), &s); err != nil {
		t.Fatal(err)
	}
	n, err := Build(s, DocResolver{Doc: model.NewDocument("x")})
	if err != nil {
		t.Fatal(err)
	}
	if n.Layout.Mode != model.LayoutVertical || n.Layout.Padding.Left != 20 || n.LayoutChild.SizingV != model.SizingHug {
		t.Fatalf("layout = %+v sizing %+v", n.Layout, n.LayoutChild)
	}
	if n.Children[0].Text.Style.FontWeight != 700 || n.Children[1].LayoutChild.SizingH != model.SizingFill {
		t.Fatal("children wrong")
	}
	if n.Children[1].Fills[0].Type != model.PaintLinear || len(n.Effects) != 1 {
		t.Fatal("paints wrong")
	}
	d := Describe(n, -1)
	if d.Layout != "column" || len(d.Children) != 2 || d.Children[0].Text != "Title" {
		t.Fatalf("describe = %+v", d)
	}
}

func TestBuildErrorsNamePath(t *testing.T) {
	_, err := Build(Node{Type: "frame", Children: []Node{{Type: "blob"}}}, DocResolver{Doc: model.NewDocument("x")})
	if err == nil || err.Error() != `frame.children[0](blob): unknown layer type "blob"` {
		t.Fatalf("err = %v", err)
	}
}
