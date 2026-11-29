package importer

import "testing"

func TestDetect(t *testing.T) {
	cases := []struct {
		name string
		data string
		want Format
	}{
		{"a.svg", `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"/>`, KindSVG},
		{"noext", `<svg></svg>`, KindSVG},
		{"x.json", `{"name": "F", "document": {"children": []}}`, KindFigma},
		{"x", `{"nodes": {}}`, KindFigma},
		{"d", `{"schema": 1, "pages": []}`, KindDtool},
		{"p", "\x89PNG\r\n\x1a\nrest", KindPNG},
		{"j", "\xff\xd8\xff\xe0", KindJPEG},
		{"z", "\x1f\x8b\x08", KindDtool},
		{"file.dtool", "garbage", KindDtool},
		{"file.txt", "garbage", KindUnknown},
	}
	for _, c := range cases {
		if got := Detect(c.name, []byte(c.data)); got != c.want {
			t.Errorf("Detect(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}
