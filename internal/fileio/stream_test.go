package fileio

import (
	"bytes"
	"encoding/json"
	"testing"

	"designtool/internal/model"
)

func TestStreamMatchesMarshalIndent(t *testing.T) {
	d := model.NewDocument("Doc")
	d.Pages = append(d.Pages, &model.Page{ID: "page:9", Name: "Empty", Children: []*model.Node{}})
	d.Pages[0].Children = []*model.Node{
		{ID: "a", Type: model.TypeFrame, Name: "A <b>", W: 10, H: 10, Children: []*model.Node{{ID: "b", Type: model.TypeText, Name: "T", Text: &model.Text{Characters: "hi \"q\" & <x>"}}}},
		{ID: "c", Type: model.TypeVector, Name: "V", PathData: "M0 0L1 1Z"},
	}
	d.Reindex()
	want, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	var got bytes.Buffer
	if err := writeDocument(&got, d); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Bytes(), want) {
		t.Fatalf("differs:\n%s\n---\n%s", got.Bytes(), want)
	}
	back, err := Decode(got.Bytes())
	if err != nil || len(back.Pages) != 2 || back.Pages[0].Children[0].Children[0].Text.Characters != "hi \"q\" & <x>" {
		t.Fatalf("round trip: %v", err)
	}
}
