package writer

// entry is one indirect object slot: a value or a stream, once set.
type entry struct {
	obj    Object
	stream *Stream
	set    bool
}
