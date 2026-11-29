package react

// Options configures Generate.
type Options struct {
	// CSSModules writes styles to a CSS module and uses className
	// instead of inline style objects.
	CSSModules bool
	// FileName is the base name of the generated files, without
	// extension; the first layer's PascalCase name when empty.
	FileName string
}
