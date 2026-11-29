package testdoc

import "designtool/internal/model"

// newButton builds the main component: a hugging auto layout row with a
// label exposed as a text property.
func newButton() *model.Node {
	label := newText(LabelID, "Label", "Click", 14, 600)
	label.PropRefs = map[string]string{"characters": "Label"}
	label.Fills = []model.Paint{model.SolidHex("#ffffff")}
	label.X, label.Y = 16, 8
	return &model.Node{
		ID: ButtonID, Type: model.TypeComponent, Name: "Button", X: 400, Y: 0, W: 90, H: 36,
		Fills:        []model.Paint{model.SolidHex("#000000")},
		Bindings:     map[string]string{model.BindFill: BrandVarID},
		CornerRadius: 6,
		Layout: &model.AutoLayout{Mode: model.LayoutHorizontal, Padding: model.Padding{Top: 8, Right: 16, Bottom: 8, Left: 16},
			PrimaryAlign: model.AlignCenter, CounterAlign: model.AlignCenter},
		LayoutChild:   model.LayoutChild{SizingH: model.SizingHug, SizingV: model.SizingHug},
		ComponentDefs: []model.ComponentPropDef{{Name: "Label", Type: model.PropText, Default: "Click"}},
		Children:      []*model.Node{label},
	}
}

// newCard builds the exported frame.
func newCard(button *model.Node) *model.Node {
	title := newText(TitleID, "Title", "Hello <world>", 24, 700)
	title.Text.AutoResize = model.TextAutoWidth
	title.X, title.Y = 24, 24
	hero := &model.Node{
		ID: HeroID, Type: model.TypeRectangle, Name: "Hero", X: 24, Y: 70, W: 272, H: 120, CornerRadius: 12,
		Fills:       []model.Paint{model.LinearGradient(90, model.MustColor("#ff0080"), model.MustColor("#7928ca"))},
		Effects:     []model.Effect{model.DropShadow(model.MustColor("#00000040"), 0, 4, 16, 2)},
		LayoutChild: model.LayoutChild{SizingH: model.SizingFill},
	}
	avatar := &model.Node{
		ID: AvatarID, Type: model.TypeEllipse, Name: "Avatar", X: 24, Y: 206, W: 40, H: 40,
		Fills:   []model.Paint{model.SolidHex("#ffcc00")},
		Strokes: []model.Paint{model.SolidHex("#333333")},
		Stroke:  model.Stroke{Weight: 2, Align: model.StrokeInside},
	}
	star := &model.Node{
		ID: StarID, Type: model.TypeStar, Name: "Star", X: 24, Y: 262, W: 24, H: 24, PointCount: 5, InnerRadius: 0.5,
		Fills: []model.Paint{model.SolidHex("#ff9900")},
	}
	inst := button.Clone()
	inst.ID, inst.Type, inst.Name, inst.ComponentID, inst.SourceID = InstanceID, model.TypeInstance, "Buy button", ButtonID, ButtonID
	inst.ComponentDefs = nil
	inst.PropValues = map[string]string{"Label": "Buy now"}
	inst.X, inst.Y = 24, 302
	inst.Children[0].X, inst.Children[0].Y = 16, 8
	inst.Children[0].ID, inst.Children[0].SourceID = "node:inst-label", LabelID
	inst.Children[0].Text.Characters = "Buy now"
	badge := &model.Node{
		ID: BadgeID, Type: model.TypeRectangle, Name: "Badge", X: 260, Y: -8, W: 32, H: 32, Rotation: 15,
		Fills:       []model.Paint{{Type: model.PaintImage, ImageRef: ImageRef, ScaleMode: model.ScaleFill}},
		LayoutChild: model.LayoutChild{Absolute: true},
	}
	return &model.Node{
		ID: CardID, Type: model.TypeFrame, Name: "Card", X: 0, Y: 0, W: 320, H: 400,
		Fills:         []model.Paint{model.SolidHex("#ffffff")},
		Strokes:       []model.Paint{model.SolidHex("#e5e5e5")},
		ClipContent:   true,
		CornerRadius:  16,
		Bindings:      map[string]string{model.BindGap: GapVarID},
		VariableModes: map[string]string{ThemeID: DarkMode},
		Layout: &model.AutoLayout{Mode: model.LayoutVertical, Gap: 8, Padding: model.UniformPadding(24),
			PrimaryAlign: model.AlignStart, CounterAlign: model.AlignStart},
		Children: []*model.Node{title, hero, avatar, star, inst, badge},
	}
}

// newText builds a text layer.
func newText(id, name, chars string, size float64, weight int) *model.Node {
	ts := model.DefaultTextStyle()
	ts.FontSize, ts.FontWeight = size, weight
	return &model.Node{
		ID: id, Type: model.TypeText, Name: name, W: 120, H: size * 1.25,
		Fills: []model.Paint{model.SolidHex("#111111")},
		Text:  &model.Text{Characters: chars, Style: ts, AutoResize: model.TextAutoWidth},
	}
}
