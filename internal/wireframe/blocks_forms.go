package wireframe

import "designtool/internal/spec"

func init() {
	register(Block{Key: "button", Name: "Button", Category: "Forms", Build: func() spec.Node { return button("Button", true) }})
	register(Block{Key: "button-secondary", Name: "Secondary button", Category: "Forms", Build: func() spec.Node { return button("Cancel", false) }})
	register(Block{Key: "input", Name: "Text field", Category: "Forms", Build: func() spec.Node { return input("Email", "you@example.com") }})
	register(Block{Key: "checkbox", Name: "Checkbox", Category: "Forms", Build: checkbox})
	register(Block{Key: "toggle", Name: "Toggle", Category: "Forms", Build: toggle})
	register(Block{Key: "search", Name: "Search bar", Category: "Forms", Build: search})
	register(Block{Key: "form", Name: "Sign in form", Category: "Forms", Build: signInForm})
}

func button(label string, primary bool) spec.Node {
	b := spec.Node{Type: "frame", Name: "Button", Layout: "row", Align: "center", Justify: "center",
		Padding: []any{10.0, 18.0}, Radius: 8, Fill: ink,
		Children: []spec.Node{text(label, 14, "semibold", surface)}}
	if !primary {
		b.Fill, b.Stroke = surface, line
		b.Children = []spec.Node{text(label, 14, "semibold", ink)}
	}
	return b
}

func input(label, hint string) spec.Node {
	return spec.Node{Type: "frame", Name: "Field", Width: 320, Layout: "column", Gap: 6.0, Fill: "none",
		Children: []spec.Node{
			text(label, 13, "medium", ink),
			{Type: "frame", Name: "Input", Width: "fill", Height: 40, Layout: "row", Align: "center",
				Padding: []any{0.0, 12.0}, Radius: 8, Fill: surface, Stroke: line,
				Children: []spec.Node{text(hint, 14, nil, muted)}},
		}}
}

func checkbox() spec.Node {
	return spec.Node{Type: "frame", Name: "Checkbox", Layout: "row", Gap: 8.0, Align: "center", Fill: "none",
		Children: []spec.Node{{Type: "rect", Name: "Box", Width: 18, Height: 18, Radius: 4, Fill: surface, Stroke: ink, StrokeW: 1.5},
			text("Remember me", 14, nil, ink)}}
}

func toggle() spec.Node {
	return spec.Node{Type: "frame", Name: "Toggle", Width: 40, Height: 24, Radius: 12, Fill: ink,
		Children: []spec.Node{{Type: "ellipse", Name: "Knob", X: 19, Y: 3, Width: 18, Height: 18, Fill: surface}}}
}

func search() spec.Node {
	return spec.Node{Type: "frame", Name: "Search", Width: 360, Height: 40, Layout: "row", Gap: 8.0, Align: "center",
		Padding: []any{0.0, 12.0}, Radius: 20, Fill: canvas,
		Children: []spec.Node{{Type: "ellipse", Name: "Icon", Width: 14, Height: 14, Fill: "none", Stroke: muted, StrokeW: 2},
			text("Search…", 14, nil, muted)}}
}

func signInForm() spec.Node {
	submit := button("Sign in", true)
	submit.Width = "fill"
	return spec.Node{Type: "frame", Name: "Sign in", Width: 380, Layout: "column", Gap: 16.0, Padding: 32.0,
		Radius: 12, Fill: surface, Stroke: line, Shadow: "md",
		Children: []spec.Node{
			text("Welcome back", 24, "bold", ink),
			text("Sign in to continue", 14, nil, muted),
			grow(input("Email", "you@example.com")),
			grow(input("Password", "••••••••")),
			checkbox(),
			submit,
		}}
}

// grow makes a block fill its parent's width.
func grow(n spec.Node) spec.Node {
	n.Width = "fill"
	return n
}
