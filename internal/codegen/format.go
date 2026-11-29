package codegen

// Format is an export target.
type Format string

// Export formats.
const (
	FormatHTML   Format = "html"
	FormatCSS    Format = "css"
	FormatReact  Format = "react"
	FormatGiode  Format = "giode"
	FormatSVG    Format = "svg"
	FormatTokens Format = "tokens"
)

// Formats lists every format, for pickers.
var Formats = []Format{FormatHTML, FormatCSS, FormatReact, FormatGiode, FormatSVG, FormatTokens}
