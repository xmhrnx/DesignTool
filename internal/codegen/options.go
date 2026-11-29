package codegen

import (
	"designtool/internal/codegen/giode"
	"designtool/internal/codegen/html"
	"designtool/internal/codegen/react"
	"designtool/internal/codegen/svg"
	"designtool/internal/codegen/tokens"
)

// Options holds the options of every format; only the chosen format's
// are used.
type Options struct {
	HTML   html.Options
	React  react.Options
	Giode  giode.Options
	SVG    svg.Options
	Tokens tokens.Options
}
