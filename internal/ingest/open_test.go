package ingest

import (
	"testing"

	"designtool/internal/fileio"
	"designtool/internal/model"
)

func TestOpenData(t *testing.T) {
	data, err := fileio.Encode(model.NewDocument("Original"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := OpenData("picked.dtool", data)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Native || res.Doc.Name != "Original" {
		t.Fatalf("native document: %+v", res)
	}
	res, err = OpenData("drawing.svg", []byte(`<svg width="100" height="100"><rect width="50" height="60"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	if res.Native || res.Doc.Name != "drawing" || len(res.Doc.Pages[0].Children) != 1 {
		t.Fatalf("imported document: %+v", res)
	}
	if _, err = OpenData("broken.dtool", []byte("{")); err == nil {
		t.Fatal("accepted invalid document")
	}
}
