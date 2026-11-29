package editor

import (
	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/internal/spec"
)

// StickyColors are the sticky note colors, by name.
var StickyColors = map[string]string{
	"yellow": "#ffe58a", "orange": "#ffc98a", "pink": "#ffc2d6", "purple": "#dccbff",
	"blue": "#bfe0ff", "green": "#c4efc4", "gray": "#e6e6e6",
}

// StickySize is a new sticky note's width and height.
const StickySize = 200

// AddSticky places a sticky note centered at at (page coordinates) and
// returns it with its text layer. color is a name from StickyColors or
// a hex color.
func (e *Editor) AddSticky(text string, at geom.Vec, color string) (note, label *model.Node, err error) {
	if c, ok := StickyColors[color]; ok {
		color = c
	} else if color == "" {
		color = StickyColors["yellow"]
	}
	s := spec.Node{
		Type: "frame", Name: "Sticky", X: at.X - StickySize/2, Y: at.Y - StickySize/2,
		Width: float64(StickySize), Height: float64(StickySize), Layout: "column", Padding: 16.0,
		Fill: color, Radius: 4.0, Shadow: "sm",
		Children: []spec.Node{{Type: "text", Name: "Note", Text: text, Width: "fill", FontSize: 16, LineHeight: 1.4, Color: "#1f1f24"}},
	}
	note, err = spec.Build(s, spec.DocResolver{Doc: e.Doc})
	if err != nil {
		return nil, nil, err
	}
	note.Data = map[string]string{"kind": "sticky"}
	e.Begin("Sticky note")
	defer e.Commit()
	if _, err := e.Insert(nil, -1, note); err != nil {
		return nil, nil, err
	}
	e.Select(note.ID)
	return note, note.Children[0], nil
}
