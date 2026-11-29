package pdf

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"designtool/internal/model"
	"designtool/internal/raster"
)

// debugPath is where RENDER_DEBUG=1 writes the sample PDF.
const debugPath = "/tmp/claude-0/-home-user-designtool/1b932e44-91f8-562f-af9d-d7bcaeffcf6f/scratchpad/sample.pdf"

// mediaBoxRe reads a page's MediaBox.
var mediaBoxRe = regexp.MustCompile(`/MediaBox \[0 0 ([\d.]+) ([\d.]+)\]`)

// generateSample exports the sample document.
func generateSample(t *testing.T, opts Options) []byte {
	t.Helper()
	doc, nodes := sampleDocument(t)
	data, err := Generate(doc, nodes, opts)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if os.Getenv("RENDER_DEBUG") == "1" {
		if err := os.MkdirAll(filepath.Dir(debugPath), 0o755); err != nil {
			t.Fatalf("debug dir: %v", err)
		}
		if err := os.WriteFile(debugPath, data, 0o644); err != nil {
			t.Fatalf("write debug pdf: %v", err)
		}
		t.Logf("wrote %s", debugPath)
		writeDebugRaster(t, "sample", doc, nodes)
	}
	return data
}

// writeDebugRaster writes the rasterizer's rendering of each page next
// to the debug PDF for visual comparison.
func writeDebugRaster(t *testing.T, prefix string, doc *model.Document, nodes []*model.Node) {
	t.Helper()
	for i, n := range nodes {
		img, err := raster.RenderNodes(doc, []*model.Node{n}, raster.Options{Scale: 2, Background: &model.White})
		if err != nil {
			t.Fatalf("raster: %v", err)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			t.Fatalf("encode raster: %v", err)
		}
		path := filepath.Join(filepath.Dir(debugPath), fmt.Sprintf("%s-raster-%d.png", prefix, i+1))
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			t.Fatalf("write raster: %v", err)
		}
	}
}

func TestGenerateStructure(t *testing.T) {
	data := generateSample(t, Options{Title: "Sample – export", Background: &model.White})
	f := parsePDF(t, data)
	if pages := f.withDict("/Type /Page "); len(pages) != 2 {
		t.Errorf("want 2 pages, got %d", len(pages))
	}
	if n := len(f.withDict("/Type /Catalog")); n != 1 {
		t.Errorf("want 1 catalog, got %d", n)
	}
	if !strings.Contains(f.trailer, "/Root ") || !strings.Contains(f.trailer, "/Info ") {
		t.Errorf("trailer lacks Root or Info: %s", f.trailer)
	}
	if n := len(f.withDict("/Subtype /Type0")); n != 2 {
		t.Errorf("want 2 embedded fonts (regular and bold), got %d", n)
	}
	for _, num := range f.withDict("/Type /FontDescriptor") {
		file, ok := f.ref(f.objects[num].dict, "FontFile2")
		if !ok || len(file.data) == 0 {
			t.Fatalf("font descriptor %d has no FontFile2 program", num)
		}
		m := regexp.MustCompile(`/Length1 (\d+)`).FindStringSubmatch(file.dict)
		if m == nil || m[1] != strconv.Itoa(len(file.data)) {
			t.Errorf("FontFile2 Length1 %v does not match program size %d", m, len(file.data))
		}
	}
	if n := len(f.withDict("/CIDFontType2")); n != 2 {
		t.Errorf("want 2 CIDFontType2 fonts, got %d", n)
	}
	if n := len(f.withDict("/Encoding /Identity-H")); n != 2 {
		t.Errorf("want Identity-H encoding on both fonts, got %d", n)
	}
	checkCounts(t, f)
	checkContent(t, f)
}

// checkCounts checks images, shadings and transparency.
func checkCounts(t *testing.T, f *parsedFile) {
	t.Helper()
	if n := len(f.withDict("/Filter /DCTDecode")); n != 1 {
		t.Errorf("want the JPEG passed through once, got %d", n)
	}
	if n := len(f.withDict("/SMask ")); n < 2 {
		t.Errorf("want an image soft mask and a gradient soft mask, got %d", n)
	}
	if n := len(f.withDict("/Subtype /Image")); n != 3 {
		t.Errorf("want 3 images (PNG, its alpha, JPEG), got %d", n)
	}
	for _, want := range []string{"/ShadingType 2", "/ShadingType 3", "/FunctionType 3", "/PatternType 1", "/PatternType 2", "/S /Luminosity"} {
		if len(f.withDict(want)) == 0 {
			t.Errorf("no object with %s", want)
		}
	}
	if len(f.withDict("/S /Transparency")) < 3 {
		t.Errorf("want transparency groups for opacity and shadows")
	}
}

// checkContent checks the page content streams.
func checkContent(t *testing.T, f *parsedFile) {
	t.Helper()
	var all strings.Builder
	for _, num := range f.withDict("/Type /Page ") {
		c, ok := f.ref(f.objects[num].dict, "Contents")
		if !ok || len(c.data) == 0 {
			t.Fatalf("page %d has no decodable content", num)
		}
		if !strings.Contains(f.objects[num].dict, "/Filter") && !strings.Contains(c.dict, "/FlateDecode") {
			t.Errorf("page %d content is not compressed", num)
		}
		all.Write(c.data)
	}
	s := all.String()
	for _, want := range []string{" cm\n", "W n\n", "W* n\n", " TJ\n", " Do\n", " d\n", " gs\n"} {
		if !strings.Contains(s, want) {
			t.Errorf("page content lacks %q", strings.TrimSpace(want))
		}
	}
	if strings.Count(s, "q\n") != strings.Count(s, "Q\n") {
		t.Errorf("unbalanced q/Q in page content")
	}
	if strings.Contains(s, "1 0 0 rg") {
		t.Errorf("hidden red layer was drawn")
	}
}

func TestGenerateText(t *testing.T) {
	f := parsePDF(t, generateSample(t, Options{}))
	text := extractText(t, f)
	if !strings.Contains(text, titleText) {
		t.Errorf("title %q not extractable; got:\n%s", titleText, text)
	}
	got := strings.Join(strings.Fields(text), " ")
	if !strings.Contains(got, bodyText) {
		t.Errorf("body %q not extractable in order; got %q", bodyText, got)
	}
	if lines := strings.Count(text, "\n"); lines < 3 {
		t.Errorf("want the body wrapped onto several lines, got %d text lines", lines)
	}
}

func TestPageSizeAndScale(t *testing.T) {
	doc, nodes := sampleDocument(t)
	data, err := Generate(doc, nodes, Options{Scale: 2})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	f := parsePDF(t, data)
	want := map[string]bool{}
	for _, n := range nodes {
		b := n.WorldBounds()
		want[strconv.FormatFloat(b.W*2, 'f', 2, 64)+"x"+strconv.FormatFloat(b.H*2, 'f', 2, 64)] = true
	}
	for _, num := range f.withDict("/Type /Page ") {
		m := mediaBoxRe.FindStringSubmatch(f.objects[num].dict)
		if m == nil {
			t.Fatalf("page %d has no MediaBox", num)
		}
		w, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			t.Fatalf("page %d width: %v", num, err)
		}
		h, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			t.Fatalf("page %d height: %v", num, err)
		}
		key := strconv.FormatFloat(w, 'f', 2, 64) + "x" + strconv.FormatFloat(h, 'f', 2, 64)
		if !want[key] {
			t.Errorf("page size %s not among node bounds %v", key, want)
		}
	}
}

func TestGenerateErrors(t *testing.T) {
	doc, nodes := sampleDocument(t)
	if _, err := Generate(nil, nodes, Options{}); err == nil {
		t.Error("want an error without a document")
	}
	if _, err := Generate(doc, nil, Options{}); err == nil {
		t.Error("want an error without nodes")
	}
	hidden := &model.Node{ID: "node:h", Type: model.TypeRectangle, W: 10, H: 10, Hidden: true}
	if _, err := Generate(doc, []*model.Node{hidden}, Options{}); err == nil {
		t.Error("want an error when every node is hidden")
	}
	delete(doc.Images, pngRef)
	if _, err := Generate(doc, nodes, Options{}); err == nil || !strings.Contains(err.Error(), pngRef) {
		t.Errorf("want a missing image error, got %v", err)
	}
}
