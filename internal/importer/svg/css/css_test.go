package css

import "testing"

func TestSheetMatch(t *testing.T) {
	var s Sheet
	warn := s.Parse(`/* c */ rect { fill: red } .a { fill: blue } #x { fill: green !important }
	  g > rect { fill: black } @media print { rect { fill: gray } }`)
	if len(warn) != 2 {
		t.Fatalf("warnings = %v", warn)
	}
	normal, important := s.Match("rect", "x", []string{"a"})
	if len(normal) != 2 || normal[1].Value != "blue" || len(important) != 1 || important[0].Value != "green" {
		t.Fatalf("normal = %+v important = %+v", normal, important)
	}
}
