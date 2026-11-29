package react

// Result is the generated module.
type Result struct {
	// TSXName and TSX are the component module.
	TSXName, TSX string
	// CSSName and CSS are the stylesheet the module imports: the CSS
	// module, or the variables' custom properties for inline styles.
	// Both are empty when no stylesheet is needed.
	CSSName, CSS string
}
