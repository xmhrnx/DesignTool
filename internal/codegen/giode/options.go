package giode

// DefaultPackage is the package name used when Options.Package is empty.
const DefaultPackage = "ui"

// Import paths of the generated code.
const (
	giodeImport  = "github.com/xmhrnx/giode/v2"
	stylesImport = "github.com/xmhrnx/giode/v2/ui/styles"
)

// Options configures Generate.
type Options struct {
	// Package is the package clause of the generated file;
	// DefaultPackage when empty.
	Package string
}
