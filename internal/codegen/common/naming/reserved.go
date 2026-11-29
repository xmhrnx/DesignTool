package naming

// reserved holds Go and JavaScript/TypeScript keywords and predeclared
// names that generated identifiers must not shadow.
var reserved = map[string]bool{
	// Go keywords.
	"break": true, "case": true, "chan": true, "const": true, "continue": true,
	"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
	"func": true, "go": true, "goto": true, "if": true, "import": true,
	"interface": true, "map": true, "package": true, "range": true, "return": true,
	"select": true, "struct": true, "switch": true, "type": true, "var": true,
	// Go predeclared names.
	"bool": true, "byte": true, "error": true, "string": true, "int": true,
	"float64": true, "float32": true, "rune": true, "true": true, "false": true,
	"nil": true, "iota": true, "len": true, "cap": true, "make": true, "new": true,
	"append": true, "copy": true, "delete": true, "panic": true, "recover": true,
	"print": true, "println": true, "close": true, "min": true, "max": true,
	"clear": true, "any": true, "giode": true,
	// JavaScript / TypeScript keywords.
	"await": true, "catch": true, "class": true, "debugger": true, "do": true,
	"enum": true, "export": true, "extends": true, "finally": true, "function": true,
	"in": true, "instanceof": true, "let": true, "null": true, "super": true,
	"this": true, "throw": true, "try": true, "typeof": true, "void": true,
	"while": true, "with": true, "yield": true, "static": true, "implements": true,
	"private": true, "protected": true, "public": true, "undefined": true,
	"arguments": true, "eval": true, "props": true, "style": true, "children": true,
	"key": true, "ref": true, "React": true, "Fragment": true, "Object": true,
	"Array": true, "String": true, "Number": true, "Boolean": true, "Symbol": true,
	"Element": true, "Text": true, "Box": true, "Row": true, "Stack": true,
	"Canvas": true, "Image": true, "Map": true, "Set": true, "Math": true,
}

// IsReserved reports whether id is a keyword or predeclared name in Go
// or JavaScript, or a name the generators use themselves.
func IsReserved(id string) bool { return reserved[id] }
