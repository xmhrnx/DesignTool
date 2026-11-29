package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"testing"
)

// parsedObject is one indirect object of a parsed file.
type parsedObject struct {
	dict string
	// data is the decoded stream data (nil for non-streams).
	data []byte
}

// parsedFile is a PDF read back through its cross-reference table.
type parsedFile struct {
	objects map[int]parsedObject
	trailer string
}

// Patterns for the parts of the file the tests read back.
var (
	startxrefRe = regexp.MustCompile(`startxref\n(\d+)\n%%EOF\n$`)
	xrefHeadRe  = regexp.MustCompile(`^xref\n0 (\d+)\n`)
	lengthRe    = regexp.MustCompile(`/Length (\d+)`)
	refRe       = regexp.MustCompile(`/(\w+) (\d+) 0 R`)
)

// parsePDF checks the file structure and reads every object.
func parsePDF(t *testing.T, data []byte) *parsedFile {
	t.Helper()
	if !bytes.HasPrefix(data, []byte("%PDF-1.7\n")) {
		t.Fatalf("missing PDF 1.7 header")
	}
	m := startxrefRe.FindSubmatch(data)
	if m == nil {
		t.Fatalf("missing startxref/%%%%EOF at end of file")
	}
	xref, err := strconv.Atoi(string(m[1]))
	if err != nil || xref <= 0 || xref >= len(data) {
		t.Fatalf("bad startxref %q", m[1])
	}
	head := xrefHeadRe.FindSubmatch(data[xref:])
	if head == nil {
		t.Fatalf("startxref %d does not point at an xref table", xref)
	}
	size, err := strconv.Atoi(string(head[1]))
	if err != nil {
		t.Fatalf("bad xref size: %v", err)
	}
	entries := data[xref+len(head[0]):]
	if len(entries) < size*20 {
		t.Fatalf("xref table truncated")
	}
	if string(entries[:20]) != "0000000000 65535 f\r\n" {
		t.Fatalf("bad free entry %q", entries[:20])
	}
	f := &parsedFile{objects: make(map[int]parsedObject)}
	for i := 1; i < size; i++ {
		e := string(entries[i*20 : i*20+20])
		off, err := strconv.Atoi(e[:10])
		if err != nil || e[10:] != " 00000 n\r\n" {
			t.Fatalf("bad xref entry %d: %q", i, e)
		}
		f.objects[i] = readObject(t, data, i, off)
	}
	tr := bytes.Index(entries[size*20:], []byte("trailer\n"))
	if tr != 0 {
		t.Fatalf("trailer does not follow the xref table")
	}
	f.trailer = string(entries[size*20+len("trailer\n"):])
	if !bytes.Contains([]byte(f.trailer), []byte(fmt.Sprintf("/Size %d", size))) {
		t.Fatalf("trailer Size does not match xref size %d: %s", size, f.trailer)
	}
	return f
}

// readObject reads object num at offset off.
func readObject(t *testing.T, data []byte, num, off int) parsedObject {
	t.Helper()
	prefix := fmt.Sprintf("%d 0 obj\n", num)
	if off <= 0 || off >= len(data) || !bytes.HasPrefix(data[off:], []byte(prefix)) {
		t.Fatalf("xref offset %d of object %d does not point at %q", off, num, prefix)
	}
	body := data[off+len(prefix):]
	if !bytes.HasPrefix(body, []byte("<<")) {
		end := bytes.Index(body, []byte("\nendobj\n"))
		if end < 0 {
			t.Fatalf("object %d has no endobj", num)
		}
		return parsedObject{dict: string(body[:end])}
	}
	dictEnd := matchDict(body)
	if dictEnd < 0 {
		t.Fatalf("object %d: unbalanced dictionary", num)
	}
	obj := parsedObject{dict: string(body[:dictEnd])}
	rest := body[dictEnd:]
	if bytes.HasPrefix(rest, []byte("\nendobj\n")) {
		return obj
	}
	if !bytes.HasPrefix(rest, []byte("\nstream\n")) {
		t.Fatalf("object %d: expected stream or endobj after dictionary", num)
	}
	lm := lengthRe.FindStringSubmatch(obj.dict)
	if lm == nil {
		t.Fatalf("object %d: stream without Length", num)
	}
	n, err := strconv.Atoi(lm[1])
	if err != nil {
		t.Fatalf("object %d: bad Length: %v", num, err)
	}
	raw := rest[len("\nstream\n"):]
	if len(raw) < n || !bytes.HasPrefix(raw[n:], []byte("\nendstream\nendobj\n")) {
		t.Fatalf("object %d: Length %d does not end at endstream", num, n)
	}
	obj.data = raw[:n]
	if bytes.Contains([]byte(obj.dict), []byte("/Filter /FlateDecode")) {
		zr, err := zlib.NewReader(bytes.NewReader(raw[:n]))
		if err != nil {
			t.Fatalf("object %d: flate: %v", num, err)
		}
		dec, err := io.ReadAll(zr)
		if err != nil {
			t.Fatalf("object %d: inflate: %v", num, err)
		}
		obj.data = dec
	}
	return obj
}

// matchDict returns the index just past the dictionary starting at b[0].
func matchDict(b []byte) int {
	depth := 0
	for i := 0; i+1 < len(b); i++ {
		switch {
		case b[i] == '<' && b[i+1] == '<':
			depth++
			i++
		case b[i] == '>' && b[i+1] == '>':
			depth--
			i++
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

// withDict returns the numbers of the objects whose dictionary contains s.
func (f *parsedFile) withDict(s string) []int {
	var out []int
	for num, o := range f.objects {
		if bytes.Contains([]byte(o.dict), []byte(s)) {
			out = append(out, num)
		}
	}
	return out
}

// ref returns the object a dictionary entry /key n 0 R points at.
func (f *parsedFile) ref(dict, key string) (parsedObject, bool) {
	for _, m := range refRe.FindAllStringSubmatch(dict, -1) {
		if m[1] != key {
			continue
		}
		n, err := strconv.Atoi(m[2])
		if err != nil {
			return parsedObject{}, false
		}
		o, ok := f.objects[n]
		return o, ok
	}
	return parsedObject{}, false
}
