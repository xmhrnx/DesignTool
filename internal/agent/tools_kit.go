package agent

import (
	"fmt"

	"designtool/internal/editor"
	"designtool/internal/wireframe"
)

type blockArgs struct {
	Block  string  `json:"block" description:"block key from list_wireframe_kit"`
	Parent string  `json:"parent,omitempty"`
	X      float64 `json:"x,omitempty"`
	Y      float64 `json:"y,omitempty"`
}

type templateArgs struct {
	Template string  `json:"template" description:"landing, dashboard, mobile-login or settings"`
	X        float64 `json:"x,omitempty"`
	Y        float64 `json:"y,omitempty"`
}

type frameArgs struct {
	Device string  `json:"device" description:"device preset name from list_wireframe_kit, e.g. Phone, Desktop"`
	Name   string  `json:"name,omitempty"`
	X      float64 `json:"x,omitempty"`
	Y      float64 `json:"y,omitempty"`
}

func (t *tools) kitTools() {
	add(t, "list_wireframe_kit", "Lists wireframe blocks, screen templates and device frame presets.",
		func(*editor.Editor, struct{}) (any, error) {
			type item struct{ Key, Name, Category string }
			var bl []item
			for _, b := range wireframe.Blocks() {
				bl = append(bl, item{b.Key, b.Name, b.Category})
			}
			var tp []item
			for _, x := range wireframe.Templates() {
				tp = append(tp, item{x.Key, x.Name, "Template"})
			}
			return map[string]any{"blocks": bl, "templates": tp, "devices": wireframe.Devices}, nil
		})
	add(t, "insert_wireframe", "Inserts a wireframe block (navbar, card, form, table, ...).", func(e *editor.Editor, in blockArgs) (any, error) {
		b, ok := wireframe.Lookup(in.Block)
		if !ok {
			return nil, fmt.Errorf("unknown block %q", in.Block)
		}
		parent, err := container(e, in.Parent)
		if err != nil {
			return nil, err
		}
		s := b.Build()
		s.X, s.Y = in.X, in.Y
		n, err := e.InsertSpec(parent, -1, s)
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": n.ID}, nil
	})
	add(t, "insert_template", "Inserts a whole wireframe screen.", func(e *editor.Editor, in templateArgs) (any, error) {
		tp, ok := wireframe.LookupTemplate(in.Template)
		if !ok {
			return nil, fmt.Errorf("unknown template %q", in.Template)
		}
		s := tp.Build()
		s.X, s.Y = in.X, in.Y
		n, err := e.InsertSpec(nil, -1, s)
		if err != nil {
			return nil, err
		}
		return map[string]string{"id": n.ID}, nil
	})
	add(t, "create_frame", "Creates an empty frame at a device size.", func(e *editor.Editor, in frameArgs) (any, error) {
		for _, d := range wireframe.Devices {
			if d.Name == in.Device {
				f := editor.NewNode("FRAME")
				f.X, f.Y, f.W, f.H = in.X, in.Y, d.Width, d.Height
				f.Name = in.Name
				if f.Name == "" {
					f.Name = d.Name
				}
				n, err := e.Insert(nil, -1, f)
				if err != nil {
					return nil, err
				}
				return map[string]string{"id": n.ID}, nil
			}
		}
		return nil, fmt.Errorf("unknown device %q", in.Device)
	})
}
