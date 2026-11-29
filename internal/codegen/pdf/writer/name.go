package writer

import (
	"bytes"
	"fmt"
)

// Name is a PDF name object such as /Type; it is written without the
// leading slash here and escaped as needed.
type Name string

// WritePDF writes the name, escaping delimiters and non-printable bytes
// as #xx.
func (n Name) WritePDF(b *bytes.Buffer) {
	b.WriteByte('/')
	for i := 0; i < len(n); i++ {
		c := n[i]
		if c <= ' ' || c >= 0x7f || isDelimiter(c) || c == '#' {
			fmt.Fprintf(b, "#%02X", c)
			continue
		}
		b.WriteByte(c)
	}
}

// isDelimiter reports whether c is a PDF delimiter character.
func isDelimiter(c byte) bool {
	switch c {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	}
	return false
}
