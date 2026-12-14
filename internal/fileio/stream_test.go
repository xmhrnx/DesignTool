package fileio

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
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

// failOnce simulates a non-sticky write error in the list delimiters.
type failOnce struct {
	failed bool
}

func (w *failOnce) Write(p []byte) (int, error) {
	if !w.failed && len(p) > 0 && p[0] == '[' {
		w.failed = true
		return 0, io.ErrShortWrite
	}
	return len(p), nil
}

func TestStreamReportsDelimiterError(t *testing.T) {
	if err := writeDocument(new(failOnce), model.NewDocument("Test")); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("expected the delimiter write error, got %v", err)
	}
}
