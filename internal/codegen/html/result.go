package html

// Result is the generated page.
type Result struct {
	// HTML links to the stylesheet named in Options.
	HTML string
	// CSS is the stylesheet: a small reset, custom properties and one
	// rule per layer.
	CSS string
	// Combined is a single-file page with the CSS inlined.
	Combined string
}
