package wireframe

import "testing"

func TestDeviceCatalog(t *testing.T) {
	names := make(map[string]bool)
	groups := make(map[string]bool)
	last := ""
	for _, d := range Devices {
		if d.Name == "" || names[d.Name] {
			t.Errorf("missing or duplicate MCP preset name %q", d.Name)
		}
		names[d.Name] = true
		if d.Width <= 0 || d.Height <= 0 {
			t.Errorf("invalid size for %s", d.Name)
		}
		if last != d.Group {
			if groups[d.Group] || d.Group == "" {
				t.Errorf("missing or repeated Kit heading %q", d.Group)
			}
			groups[d.Group] = true
			last = d.Group
		}
	}
}
