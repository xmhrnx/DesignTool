package wireframe

import "designtool/internal/spec"

func init() {
	register(Block{Key: "card", Name: "Card", Category: "Content", Build: card})
	register(Block{Key: "image", Name: "Image placeholder", Category: "Content", Build: func() spec.Node { return placeholder("Image", 320.0, 200.0) }})
	register(Block{Key: "avatar", Name: "Avatar", Category: "Content", Build: avatar})
	register(Block{Key: "list", Name: "List", Category: "Content", Build: list})
	register(Block{Key: "table", Name: "Table", Category: "Content", Build: table})
	register(Block{Key: "hero", Name: "Hero", Category: "Content", Build: hero})
	register(Block{Key: "stat", Name: "Stat tile", Category: "Content", Build: stat})
	register(Block{Key: "modal", Name: "Modal dialog", Category: "Overlays", Build: modal})
	register(Block{Key: "toast", Name: "Toast", Category: "Overlays", Build: toast})
	register(Block{Key: "paragraph", Name: "Paragraph", Category: "Content", Build: paragraph})
}

func card() spec.Node {
	return spec.Node{Type: "frame", Name: "Card", Width: 320, Layout: "column", Gap: 12.0, Padding: 16.0,
		Radius: 12, Fill: surface, Stroke: line,
		Children: []spec.Node{
			grow(placeholder("Cover", "fill", 160.0)),
			text("Card title", 18, "semibold", ink),
			{Type: "text", Text: "Short supporting text that describes the content of this card.", FontSize: 14, Color: muted, Width: "fill"},
			button("Action", false),
		}}
}

func avatar() spec.Node {
	return spec.Node{Type: "frame", Name: "Avatar row", Layout: "row", Gap: 12.0, Align: "center", Fill: "none",
		Children: []spec.Node{{Type: "ellipse", Name: "Avatar", Width: 40, Height: 40, Fill: fill},
			{Type: "frame", Name: "Name", Layout: "column", Gap: 2.0, Fill: "none",
				Children: []spec.Node{text("Jordan Lee", 14, "semibold", ink), text("Product designer", 12, nil, muted)}}}}
}

func list() spec.Node {
	rows := []spec.Node{}
	for _, l := range []string{"First item", "Second item", "Third item", "Fourth item"} {
		rows = append(rows, spec.Node{Type: "frame", Name: l, Width: "fill", Layout: "row", Justify: "between",
			Align: "center", Padding: []any{12.0, 16.0}, Fill: surface, Stroke: line,
			Children: []spec.Node{text(l, 14, nil, ink), text("›", 16, nil, muted)}})
	}
	return spec.Node{Type: "frame", Name: "List", Width: 360, Layout: "column", Radius: 10, Fill: surface, Children: rows}
}

func table() spec.Node {
	row := func(cells []string, head bool) spec.Node {
		kids := []spec.Node{}
		for _, c := range cells {
			t := text(c, 13, ifThen(head, "semibold", nil), ifThen(head, muted, ink).(string))
			kids = append(kids, spec.Node{Type: "frame", Name: c, Width: "fill", Layout: "row", Padding: []any{10.0, 12.0}, Fill: "none", Children: []spec.Node{t}})
		}
		bg := surface
		if head {
			bg = canvas
		}
		return spec.Node{Type: "frame", Name: "Row", Width: "fill", Layout: "row", Fill: bg, Stroke: line, Children: kids}
	}
	return spec.Node{Type: "frame", Name: "Table", Width: 640, Layout: "column", Radius: 8, Fill: surface, Clip: boolPtr(true),
		Children: []spec.Node{row([]string{"Name", "Status", "Owner", "Updated"}, true),
			row([]string{"Website", "Active", "Sam", "Today"}, false),
			row([]string{"Mobile app", "Draft", "Alex", "Yesterday"}, false),
			row([]string{"Brand kit", "Review", "Kim", "Mon"}, false)}}
}

func hero() spec.Node {
	return spec.Node{Type: "frame", Name: "Hero", Width: 1200, Layout: "row", Gap: 48.0, Align: "center",
		Padding: []any{80.0, 64.0}, Fill: surface,
		Children: []spec.Node{
			{Type: "frame", Name: "Copy", Width: "fill", Layout: "column", Gap: 20.0, Fill: "none", Children: []spec.Node{
				{Type: "text", Text: "A headline that explains the value", FontSize: 48, FontWeight: "bold", Color: ink, Width: "fill"},
				{Type: "text", Text: "A sentence or two of supporting copy that expands on the headline.", FontSize: 18, Color: muted, Width: "fill"},
				{Type: "frame", Name: "Actions", Layout: "row", Gap: 12.0, Fill: "none", Children: []spec.Node{button("Get started", true), button("Learn more", false)}},
			}},
			placeholder("Hero image", 520.0, 360.0),
		}}
}

func stat() spec.Node {
	return spec.Node{Type: "frame", Name: "Stat", Width: 220, Layout: "column", Gap: 6.0, Padding: 20.0, Radius: 12,
		Fill: surface, Stroke: line,
		Children: []spec.Node{text("Revenue", 13, nil, muted), text("$48,200", 28, "bold", ink), text("+12% this month", 12, nil, muted)}}
}

func modal() spec.Node {
	confirm := button("Confirm", true)
	return spec.Node{Type: "frame", Name: "Modal", Width: 440, Layout: "column", Gap: 16.0, Padding: 24.0,
		Radius: 14, Fill: surface, Shadow: "xl",
		Children: []spec.Node{
			text("Dialog title", 20, "bold", ink),
			{Type: "text", Text: "Explain what happens next and what the user should decide.", FontSize: 14, Color: muted, Width: "fill"},
			{Type: "frame", Name: "Actions", Width: "fill", Layout: "row", Gap: 8.0, Justify: "end", Fill: "none",
				Children: []spec.Node{button("Cancel", false), confirm}},
		}}
}

func toast() spec.Node {
	return spec.Node{Type: "frame", Name: "Toast", Layout: "row", Gap: 12.0, Align: "center", Padding: []any{12.0, 16.0},
		Radius: 10, Fill: ink, Shadow: "lg",
		Children: []spec.Node{text("Changes saved", 14, "medium", surface), text("Undo", 14, "semibold", line)}}
}

func paragraph() spec.Node {
	return spec.Node{Type: "text", Width: 480.0, FontSize: 15, Color: ink, LineHeight: 1.5,
		Text: "Lorem ipsum dolor sit amet, consectetur adipiscing elit. Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua."}
}

func boolPtr(b bool) *bool { return &b }
