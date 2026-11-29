package wire

// ForeignSymbol is a symbol master copied from a library.
type ForeignSymbol struct {
	LibraryID         string `json:"libraryID"`
	SourceLibraryName string `json:"sourceLibraryName"`
	SymbolMaster      *Layer `json:"symbolMaster"`
}
