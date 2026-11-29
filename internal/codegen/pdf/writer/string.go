package writer

import (
	"bytes"
	"encoding/hex"
	"unicode/utf16"
)

// String is a PDF literal string such as (Hello); bytes are written
// as-is with parentheses, backslashes and control bytes escaped.
type String string

// HexString is a PDF hexadecimal string such as <48656C6C6F>.
type HexString []byte

// WritePDF writes the literal string with escapes.
func (s String) WritePDF(b *bytes.Buffer) {
	b.WriteByte('(')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '(', ')', '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte(')')
}

// WritePDF writes the bytes as upper-case hex in angle brackets.
func (h HexString) WritePDF(b *bytes.Buffer) {
	b.WriteByte('<')
	dst := make([]byte, hex.EncodedLen(len(h)))
	hex.Encode(dst, h)
	b.Write(bytes.ToUpper(dst))
	b.WriteByte('>')
}

// TextString encodes s as a PDF text string: a literal string when it is
// plain ASCII, otherwise UTF-16BE with a byte order mark.
func TextString(s string) Object {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 || s[i] < 0x20 {
			ascii = false
			break
		}
	}
	if ascii {
		return String(s)
	}
	out := []byte{0xFE, 0xFF}
	for _, u := range utf16.Encode([]rune(s)) {
		out = append(out, byte(u>>8), byte(u))
	}
	return HexString(out)
}
