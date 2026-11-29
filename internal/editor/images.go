package editor

// AddImages adds image data (hash -> bytes) to the document.
func (e *Editor) AddImages(images map[string][]byte) {
	e.Begin("Add images")
	defer e.Commit()
	e.touchMeta()
	if e.Doc.Images == nil {
		e.Doc.Images = map[string][]byte{}
	}
	for k, v := range images {
		e.Doc.Images[k] = v
	}
}
