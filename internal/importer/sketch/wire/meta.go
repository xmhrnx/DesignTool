package wire

// Meta is meta.json: which app and file format version wrote the file.
type Meta struct {
	App        string `json:"app"`
	AppVersion string `json:"appVersion"`
	Version    int    `json:"version"`
}
