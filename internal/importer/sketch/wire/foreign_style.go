package wire

// ForeignStyle is a shared style copied from a library.
type ForeignStyle struct {
	SourceLibraryName string      `json:"sourceLibraryName"`
	RemoteStyleID     string      `json:"remoteStyleID"`
	LocalSharedStyle  SharedStyle `json:"localSharedStyle"`
}
