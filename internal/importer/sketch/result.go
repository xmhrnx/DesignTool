package sketch

import "designtool/internal/model"

// Result is an imported Sketch file: a complete document with IDs
// assigned, and what could not be imported faithfully.
type Result struct {
	Doc      *model.Document
	Warnings []string
}
