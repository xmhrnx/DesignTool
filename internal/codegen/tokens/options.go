package tokens

// ExtensionKey is the "$extensions" key holding designtool data.
const ExtensionKey = "com.designtool"

// Options configures Generate.
type Options struct {
	// Mode is the name of the variable mode whose values become
	// "$value"; each collection's default mode when empty or unknown.
	Mode string
	// NoStyles leaves shared styles out.
	NoStyles bool
	// Indent is the JSON indentation; two spaces when empty.
	Indent string
}
