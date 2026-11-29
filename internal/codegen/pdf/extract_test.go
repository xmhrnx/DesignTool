package pdf

import (
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

// Patterns for reading text back out of content streams.
var (
	bfcharRe = regexp.MustCompile(`<([0-9A-F]{4})> <([0-9A-F]+)>`)
	textOpRe = regexp.MustCompile(`/(F\d+) [\d.]+ Tf|\[([^\]]*)\] TJ`)
	hexRunRe = regexp.MustCompile(`<([0-9a-fA-F]*)>`)
	fontsRe  = regexp.MustCompile(`/Font <<([^>]*)>>`)
)

// toUnicodeMaps reads each font resource's ToUnicode CMap: resource name
// to glyph code to text.
func toUnicodeMaps(t *testing.T, f *parsedFile) map[string]map[uint16]string {
	t.Helper()
	res := f.withDict("/ProcSet")
	if len(res) != 1 {
		t.Fatalf("want one shared resource dictionary, got %d", len(res))
	}
	fm := fontsRe.FindStringSubmatch(f.objects[res[0]].dict)
	if fm == nil {
		t.Fatalf("resource dictionary has no fonts")
	}
	out := make(map[string]map[uint16]string)
	for _, m := range refRe.FindAllStringSubmatch(fm[1], -1) {
		font, ok := f.ref(fm[1], m[1])
		if !ok {
			t.Fatalf("font %s missing", m[1])
		}
		cmap, ok := f.ref(font.dict, "ToUnicode")
		if !ok || cmap.data == nil {
			t.Fatalf("font %s has no ToUnicode stream", m[1])
		}
		codes := make(map[uint16]string)
		for _, e := range bfcharRe.FindAllStringSubmatch(string(cmap.data), -1) {
			code, err := strconv.ParseUint(e[1], 16, 16)
			if err != nil {
				t.Fatalf("bad bfchar code %q", e[1])
			}
			codes[uint16(code)] = decodeUTF16Hex(t, e[2])
		}
		out[m[1]] = codes
	}
	return out
}

// decodeUTF16Hex decodes hex UTF-16BE text.
func decodeUTF16Hex(t *testing.T, s string) string {
	t.Helper()
	raw, err := hex.DecodeString(s)
	if err != nil || len(raw)%2 != 0 {
		t.Fatalf("bad UTF-16 hex %q", s)
	}
	u := make([]uint16, len(raw)/2)
	for i := range u {
		u[i] = uint16(raw[2*i])<<8 | uint16(raw[2*i+1])
	}
	return string(utf16.Decode(u))
}

// extractText decodes every TJ in every stream through the ToUnicode
// maps, one line per TJ.
func extractText(t *testing.T, f *parsedFile) string {
	t.Helper()
	maps := toUnicodeMaps(t, f)
	var b strings.Builder
	for num := 1; num <= len(f.objects); num++ {
		data := f.objects[num].data
		if data == nil || !strings.Contains(string(data), "TJ") {
			continue
		}
		var codes map[uint16]string
		for _, m := range textOpRe.FindAllStringSubmatch(string(data), -1) {
			if m[1] != "" {
				codes = maps[m[1]]
				continue
			}
			if codes == nil {
				t.Fatalf("object %d: TJ before Tf", num)
			}
			for _, h := range hexRunRe.FindAllStringSubmatch(m[2], -1) {
				raw, err := hex.DecodeString(h[1])
				if err != nil || len(raw)%2 != 0 {
					t.Fatalf("object %d: bad glyph string %q", num, h[1])
				}
				for i := 0; i < len(raw); i += 2 {
					code := uint16(raw[i])<<8 | uint16(raw[i+1])
					s, ok := codes[code]
					if !ok {
						t.Fatalf("object %d: glyph %04X has no ToUnicode entry", num, code)
					}
					b.WriteString(s)
				}
			}
			b.WriteByte('\n')
		}
	}
	return b.String()
}
