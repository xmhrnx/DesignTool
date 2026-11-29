package writer

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"testing"
)

func TestFormatReal(t *testing.T) {
	cases := map[float64]string{0: "0", -0.00001: "0", 1.5: "1.5", 1.0 / 3: "0.3333", -2: "-2", 1e7: "10000000"}
	for in, want := range cases {
		if got := FormatReal(in); got != want {
			t.Errorf("FormatReal(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestSyntax(t *testing.T) {
	var b bytes.Buffer
	Dict{"Type": Name("A B"), "S": String("a(b)\\"), "H": HexString{0xAB}, "R": Ref(3), "Arr": Array{Int(1), Bool(true), nil}}.WritePDF(&b)
	want := `<< /Type /A#20B /Arr [1 true null] /H <AB> /R 3 0 R /S (a\(b\)\\) >>`
	if b.String() != want {
		t.Errorf("got %s, want %s", b.String(), want)
	}
	if s, ok := TextString("é").(HexString); !ok || !bytes.Equal(s, []byte{0xFE, 0xFF, 0, 0xE9}) {
		t.Errorf("TextString(é) = %v", TextString("é"))
	}
}

func TestBytesXref(t *testing.T) {
	w := New()
	pages := w.Alloc()
	s, err := NewFlateStream(nil, []byte("0 0 m 1 1 l S"))
	if err != nil {
		t.Fatal(err)
	}
	content := w.AddStream(s)
	if err := w.Set(pages, Dict{"Type": Name("Pages"), "Kids": Array{}, "Count": Int(0), "X": content}); err != nil {
		t.Fatal(err)
	}
	root := w.Add(Dict{"Type": Name("Catalog"), "Pages": pages})
	data, err := w.Bytes(root, 0)
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`startxref\n(\d+)\n`).FindSubmatch(data)
	if m == nil {
		t.Fatal("no startxref")
	}
	off, err := strconv.Atoi(string(m[1]))
	if err != nil {
		t.Fatal(err)
	}
	table := data[off:]
	if !bytes.HasPrefix(table, []byte("xref\n0 4\n")) {
		t.Fatalf("bad xref head %q", table[:12])
	}
	for i := 1; i <= 3; i++ {
		e := table[9+20*i : 9+20*i+10]
		o, err := strconv.Atoi(string(e))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(data[o:], []byte(fmt.Sprintf("%d 0 obj\n", i))) {
			t.Errorf("object %d offset %d wrong", i, o)
		}
	}
	if _, err := New().Bytes(1, 0); err == nil {
		t.Error("want an error for a missing catalog")
	}
	w2 := New()
	r := w2.Alloc()
	if _, err := w2.Bytes(r, 0); err == nil {
		t.Error("want an error for an unset object")
	}
}
