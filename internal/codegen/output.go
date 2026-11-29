package codegen

// File is one generated file.
type File struct {
	Name    string
	Content string
}

// Output is the result of an export.
type Output struct {
	// Files are the files to write, the main one first.
	Files []File
	// Primary is the content to preview: a single-file page for HTML,
	// the source or image otherwise.
	Primary string
}
