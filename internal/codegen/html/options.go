package html

// DefaultStylesheet is the stylesheet file name the page links to when
// Options.Stylesheet is empty.
const DefaultStylesheet = "styles.css"

// Options configures Generate.
type Options struct {
	// Title is the page title; the first layer's name when empty.
	Title string
	// ClassPrefix is prepended to every generated class name.
	ClassPrefix string
	// Stylesheet is the file name HTML links to; DefaultStylesheet when
	// empty.
	Stylesheet string
	// NoHeadings writes every text as <p> instead of picking h1-h3 by
	// font size.
	NoHeadings bool
}
