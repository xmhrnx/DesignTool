package pdfimage

import (
	"designtool/internal/codegen/pdf/writer"
)

// Image is an encoded image XObject ready to be written.
type Image struct {
	// Width and Height are the image size in pixels.
	Width, Height int
	// Stream is the image XObject without its SMask entry.
	Stream *writer.Stream
	// Mask is the soft mask image for non-opaque images, nil otherwise.
	Mask *writer.Stream
}
