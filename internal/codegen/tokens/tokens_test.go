package tokens

import (
	"encoding/json"
	"testing"

	"designtool/internal/codegen/common/testdoc"
	"designtool/internal/model"
)

// lookup walks a decoded token file along path.
func lookup(m map[string]any, path ...string) any {
	var cur any = m
	for _, p := range path {
		obj, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = obj[p]
	}
	return cur
}

func TestGenerate(t *testing.T) {
	doc, _ := testdoc.New()
	tests := []struct {
		name string
		opts Options
		path []string
		want any
	}{
		{"color default mode", Options{}, []string{"Theme", "color", "brand", "$value"}, "#3366ff"},
		{"color dark mode", Options{Mode: "Dark"}, []string{"Theme", "color", "brand", "$value"}, "#99bbff"},
		{"number", Options{}, []string{"Theme", "space", "gap", "$type"}, "number"},
		{"modes extension", Options{}, []string{"Theme", "space", "gap", "$extensions", ExtensionKey, "modes", "Dark"}, 16.0},
		{"alias", Options{}, []string{"Theme", "color", "accent", "$value"}, "{Theme.color.brand}"},
		{"fill style", Options{}, []string{"styles", "Surface", "Card", "$value"}, "#ffffff"},
		{"text style", Options{}, []string{"styles", "Heading", "$value", "fontSize"}, "24px"},
		{"shadow style", Options{}, []string{"styles", "Elevation", "1", "$value", "offsetY"}, "4px"},
		{"no styles", Options{NoStyles: true}, []string{"styles"}, nil},
	}
	for _, tt := range tests {
		src, err := Generate(doc, tt.opts)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(src), &m); err != nil {
			t.Fatalf("%s: invalid JSON: %v", tt.name, err)
		}
		if got := lookup(m, tt.path...); got != tt.want {
			t.Errorf("%s: %v = %#v, want %#v", tt.name, tt.path, got, tt.want)
		}
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(d *model.Document)
	}{
		{"token and group", func(d *model.Document) {
			d.Variables = append(d.Variables, &model.Variable{ID: "var:x", CollectionID: testdoc.ThemeID, Name: "color",
				Type: model.VarNumber, Values: map[string]model.Value{testdoc.LightMode: model.NumberValue(1)}})
		}},
		{"bad alias", func(d *model.Document) { d.Variables[1].Values[testdoc.LightMode] = model.AliasValue("var:none") }},
		{"no value", func(d *model.Document) { d.Variables[0].Values = nil }},
	}
	for _, tt := range tests {
		doc, _ := testdoc.New()
		tt.mutate(doc)
		if _, err := Generate(doc, Options{}); err == nil {
			t.Errorf("%s: want an error", tt.name)
		}
	}
	if _, err := Generate(nil, Options{}); err == nil {
		t.Error("nil doc: want an error")
	}
}
