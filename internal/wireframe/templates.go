package wireframe

import "designtool/internal/spec"

// Template is a whole-screen starting point.
type Template struct {
	Key   string
	Name  string
	Build func() spec.Node
}

// Templates lists the screen templates.
func Templates() []Template {
	return []Template{
		{Key: "landing", Name: "Landing page", Build: landing},
		{Key: "dashboard", Name: "Dashboard", Build: dashboard},
		{Key: "mobile-login", Name: "Mobile sign in", Build: mobileLogin},
		{Key: "settings", Name: "Settings", Build: settings},
	}
}

// LookupTemplate finds a template by key.
func LookupTemplate(key string) (Template, bool) {
	for _, t := range Templates() {
		if t.Key == key {
			return t, true
		}
	}
	return Template{}, false
}

func landing() spec.Node {
	features := []spec.Node{}
	for i := 0; i < 3; i++ {
		features = append(features, grow(card()))
	}
	return spec.Node{Type: "frame", Name: "Landing page", Width: 1200, Layout: "column", Fill: surface,
		Children: []spec.Node{navbar(), hero(),
			{Type: "frame", Name: "Features", Width: "fill", Layout: "row", Gap: 24.0, Padding: []any{48.0, 64.0}, Fill: canvas, Children: features},
			footer()}}
}

func dashboard() spec.Node {
	stats := []spec.Node{}
	for i := 0; i < 4; i++ {
		stats = append(stats, grow(stat()))
	}
	tbl := table()
	tbl.Width = "fill"
	return spec.Node{Type: "frame", Name: "Dashboard", Width: 1440, Height: 900, Layout: "row", Fill: canvas,
		Children: []spec.Node{sidebar(),
			{Type: "frame", Name: "Main", Width: "fill", Height: "fill", Layout: "column", Gap: 24.0, Padding: 32.0, Fill: "none",
				Children: []spec.Node{
					{Type: "frame", Name: "Header", Width: "fill", Layout: "row", Justify: "between", Align: "center", Fill: "none",
						Children: []spec.Node{text("Overview", 28, "bold", ink), search()}},
					{Type: "frame", Name: "Stats", Width: "fill", Layout: "row", Gap: 16.0, Fill: "none", Children: stats},
					tbl,
				}}}}
}

func mobileLogin() spec.Node {
	form := signInForm()
	form.Width, form.Shadow, form.Stroke = "fill", nil, ""
	return spec.Node{Type: "frame", Name: "Mobile sign in", Width: 390, Height: 844, Layout: "column", Justify: "center",
		Padding: 8.0, Fill: surface, Children: []spec.Node{form}}
}

func settings() spec.Node {
	row := func(label string) spec.Node {
		return spec.Node{Type: "frame", Name: label, Width: "fill", Layout: "row", Justify: "between", Align: "center",
			Padding: []any{16.0, 0.0}, Fill: "none", Stroke: line,
			Children: []spec.Node{{Type: "frame", Layout: "column", Gap: 4.0, Fill: "none", Children: []spec.Node{
				text(label, 15, "medium", ink), text("A short description of this setting", 13, nil, muted)}}, toggle()}}
	}
	return spec.Node{Type: "frame", Name: "Settings", Width: 720, Layout: "column", Gap: 8.0, Padding: 40.0, Fill: surface,
		Children: []spec.Node{text("Settings", 28, "bold", ink), tabs(), row("Email notifications"), row("Two-factor authentication"),
			row("Dark mode"), row("Usage analytics")}}
}
