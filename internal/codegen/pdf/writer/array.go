package writer

import "bytes"

// Array is a PDF array.
type Array []Object

// WritePDF writes the elements separated by spaces in brackets.
func (a Array) WritePDF(b *bytes.Buffer) {
	b.WriteByte('[')
	for i, o := range a {
		if i > 0 {
			b.WriteByte(' ')
		}
		writeObject(b, o)
	}
	b.WriteByte(']')
}

// Reals builds an array of real numbers.
func Reals(vs ...float64) Array {
	a := make(Array, len(vs))
	for i, v := range vs {
		a[i] = Real(v)
	}
	return a
}

// writeObject writes o, or null for a nil object.
func writeObject(b *bytes.Buffer, o Object) {
	if o == nil {
		b.WriteString("null")
		return
	}
	o.WritePDF(b)
}
