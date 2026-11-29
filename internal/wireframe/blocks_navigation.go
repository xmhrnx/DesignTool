package wireframe

import "designtool/internal/spec"

func init() {
	register(Block{Key: "navbar", Name: "Navigation bar", Category: "Navigation", Build: navbar})
	register(Block{Key: "tabs", Name: "Tabs", Category: "Navigation", Build: tabs})
	register(Block{Key: "sidebar", Name: "Sidebar", Category: "Navigation", Build: sidebar})
	register(Block{Key: "footer", Name: "Footer", Category: "Navigation", Build: footer})
	register(Block{Key: "breadcrumbs", Name: "Breadcrumbs", Category: "Navigation", Build: breadcrumbs})
}

func navbar() spec.Node {
	links := []spec.Node{}
	for _, l := range []string{"Product", "Pricing", "Docs", "About"} {
		links = append(links, text(l, 14, nil, ink))
	}
	return spec.Node{Type: "frame", Name: "Navbar", Width: 1200, Height: 64, Layout: "row", Justify: "between",
		Align: "center", Padding: []any{0.0, 32.0}, Fill: surface, Stroke: line,
		Children: []spec.Node{
			{Type: "rect", Name: "Logo", Width: 96, Height: 28, Fill: fill, Radius: 4},
			{Type: "frame", Name: "Links", Layout: "row", Gap: 28.0, Fill: "none", Children: links},
			button("Sign up", true),
		}}
}

func tabs() spec.Node {
	items := []spec.Node{}
	for i, l := range []string{"Overview", "Activity", "Settings"} {
		st := spec.Node{Type: "frame", Name: l, Layout: "column", Padding: []any{10.0, 16.0}, Fill: "none",
			Children: []spec.Node{text(l, 14, ifThen(i == 0, "semibold", nil), ifThen(i == 0, ink, muted).(string))}}
		if i == 0 {
			st.Stroke = ink
		}
		items = append(items, st)
	}
	return spec.Node{Type: "frame", Name: "Tabs", Layout: "row", Gap: 4.0, Fill: "none", Children: items}
}

func sidebar() spec.Node {
	items := []spec.Node{text("Workspace", 12, "semibold", muted)}
	for _, l := range []string{"Dashboard", "Projects", "Team", "Reports", "Settings"} {
		items = append(items, spec.Node{Type: "frame", Name: l, Width: "fill", Layout: "row", Gap: 10.0,
			Align: "center", Padding: []any{8.0, 10.0}, Radius: 6, Fill: "none",
			Children: []spec.Node{{Type: "rect", Name: "Icon", Width: 16, Height: 16, Fill: line, Radius: 4}, text(l, 14, nil, ink)}})
	}
	return spec.Node{Type: "frame", Name: "Sidebar", Width: 240, Height: 720, Layout: "column", Gap: 4.0,
		Padding: 16.0, Fill: canvas, Children: items}
}

func footer() spec.Node {
	cols := []spec.Node{}
	for _, h := range []string{"Company", "Resources", "Legal"} {
		cols = append(cols, spec.Node{Type: "frame", Name: h, Layout: "column", Gap: 8.0, Fill: "none",
			Children: []spec.Node{text(h, 14, "semibold", ink), text("Link one", 13, nil, muted), text("Link two", 13, nil, muted), text("Link three", 13, nil, muted)}})
	}
	return spec.Node{Type: "frame", Name: "Footer", Width: 1200, Layout: "row", Gap: 64.0, Padding: []any{40.0, 32.0},
		Fill: canvas, Children: append([]spec.Node{{Type: "rect", Name: "Logo", Width: 96, Height: 28, Fill: fill, Radius: 4}}, cols...)}
}

func breadcrumbs() spec.Node {
	kids := []spec.Node{}
	for i, l := range []string{"Home", "Projects", "Website"} {
		if i > 0 {
			kids = append(kids, text("/", 13, nil, line))
		}
		kids = append(kids, text(l, 13, nil, ifThen(i == 2, ink, muted).(string)))
	}
	return spec.Node{Type: "frame", Name: "Breadcrumbs", Layout: "row", Gap: 8.0, Align: "center", Fill: "none", Children: kids}
}

func ifThen(c bool, a, b any) any {
	if c {
		return a
	}
	return b
}
