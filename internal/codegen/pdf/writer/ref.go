package writer

import (
	"bytes"
	"strconv"
)

// Ref is a reference to an indirect object by number (generation 0).
type Ref int

// WritePDF writes "n 0 R".
func (r Ref) WritePDF(b *bytes.Buffer) {
	b.WriteString(strconv.Itoa(int(r)))
	b.WriteString(" 0 R")
}
