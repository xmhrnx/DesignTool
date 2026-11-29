package wire

// Document is document.json: the page list, shared styles and the
// symbols and styles copied from libraries.
type Document struct {
	ObjectID           string                `json:"do_objectID"`
	Pages              []FileRef             `json:"pages"`
	LayerStyles        *SharedStyleContainer `json:"layerStyles"`
	LayerTextStyles    *SharedStyleContainer `json:"layerTextStyles"`
	ForeignSymbols     []ForeignSymbol       `json:"foreignSymbols"`
	ForeignLayerStyles []ForeignStyle        `json:"foreignLayerStyles"`
	ForeignTextStyles  []ForeignStyle        `json:"foreignTextStyles"`
}
