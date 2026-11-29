package svgdom

import "testing"

func TestRender(t *testing.T) {
	n := El("svg", "width", "10", "class", "icon").Add(
		El("path", "d", "M0 0", "stroke-width", "2", "fill", ""),
		&Node{Tag: "text", Text: "a<b {x}"},
	)
	tests := []struct {
		flavor Flavor
		want   string
	}{
		{SVG, "<svg width=\"10\" class=\"icon\">\n  <path d=\"M0 0\" stroke-width=\"2\" />\n  <text>a&lt;b {x}</text>\n</svg>\n"},
		{JSX, "<svg width=\"10\" className=\"icon\">\n  <path d=\"M0 0\" strokeWidth=\"2\" />\n  <text>a&lt;b &#123;x&#125;</text>\n</svg>\n"},
	}
	for _, tt := range tests {
		if got := Render(n, tt.flavor, "  ", 0); got != tt.want {
			t.Errorf("flavor %d:\n%s\nwant\n%s", tt.flavor, got, tt.want)
		}
	}
}
