package writer

import "bytes"

// Object is a PDF value that can serialize itself.
type Object interface {
	// WritePDF appends the value's PDF syntax to b.
	WritePDF(b *bytes.Buffer)
}
