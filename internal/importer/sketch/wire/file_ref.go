package wire

// FileRef points at another file of the archive (Ref, such as
// "pages/<id>" or "images/<hash>.png"), or embeds the data itself
// (Class "MSJSONOriginalDataReference").
type FileRef struct {
	Class    string    `json:"_class"`
	RefClass string    `json:"_ref_class"`
	Ref      string    `json:"_ref"`
	Data     *DataBlob `json:"data"`
}
