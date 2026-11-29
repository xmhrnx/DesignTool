package font

import "testing"

func TestParse(t *testing.T) {
	cases := map[string]Info{
		"Inter-Bold":           {"Inter", 700, false},
		"Inter-SemiBoldItalic": {"Inter", 600, true},
		"Helvetica":            {"Helvetica", 400, false},
		"SFProText-Light":      {"SFProText", 300, false},
		"Roboto-Italic":        {"Roboto", 400, true},
		"Lato-BlackIt":         {"Lato", 900, true},
	}
	for name, want := range cases {
		if got := Parse(name); got != want {
			t.Errorf("Parse(%q) = %+v, want %+v", name, got, want)
		}
	}
}
