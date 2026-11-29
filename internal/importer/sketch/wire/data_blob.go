package wire

// DataBlob is base64 data embedded in the JSON.
type DataBlob struct {
	Data string `json:"_data"`
}
