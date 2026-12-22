package editor

import (
	"reflect"
	"testing"

	"designtool/internal/model"
)

func TestStyleClipboardDetachesAndUndoesTogether(t *testing.T) {
	e, ids := selectionFixture(4)
	src, a, b, locked := e.Node(ids[0]), e.Node(ids[1]), e.Node(ids[2]), e.Node(ids[3])
	src.Fills = []model.Paint{model.LinearGradient(90, model.Black, model.White)}
	src.Strokes = []model.Paint{model.LinearGradient(20, model.White, model.Black)}
	src.Stroke = model.Stroke{Weight: 4, Dashes: []float64{3, 4}}
	src.CornerRadii = &[4]float64{1, 2, 3, 4}
	src.Effects = []model.Effect{model.DropShadow(model.Black, 3, 5, 2, 0)}
	src.BlendMode = model.BlendMultiply
	src.SetOpacity(.4)
	a.X, a.W, a.Rotation = 10, 83, 41
	locked.Locked = true
	if e.CanCopyStyle() || e.CanPasteStyle() {
		t.Fatal("commands enabled without one source or copied style")
	}
	e.Select(src.ID)
	e.CopyStyle()
	src.Fills[0].Stops[0].Color = model.White
	src.Strokes[0].Stops[0].Color = model.Black
	src.Stroke.Dashes[0], src.CornerRadii[0], src.Effects[0].Radius = 8, 9, 10
	e.Select(ids[1:]...)
	e.PasteStyle()
	if e.Changes() != 1 || len(e.LastChange().Nodes) != 2 || locked.EffectiveOpacity() != 1 {
		t.Fatal("paste must change only editable layers together")
	}
	if a.X != 10 || a.W != 83 || a.Rotation != 41 || a.BlendMode != model.BlendMultiply || a.EffectiveOpacity() != .4 {
		t.Fatal("appearance or geometry lost")
	}
	if a.Fills[0].Stops[0].Color != model.Black || a.Strokes[0].Stops[0].Color != model.White ||
		a.Stroke.Dashes[0] != 3 || a.CornerRadii[0] != 1 || a.Effects[0].Radius != 2 {
		t.Fatal("clipboard changed along with its source")
	}
	a.Fills[0].Stops[0].Color = model.White
	a.Strokes[0].Stops[0].Color = model.Black
	if b.Fills[0].Stops[0].Color != model.Black || b.Strokes[0].Stops[0].Color != model.White {
		t.Fatal("targets share paint storage")
	}
	if !e.Undo() || len(a.Strokes) != 0 || len(b.Strokes) != 0 || !e.Redo() || a.Stroke.Weight != 4 || b.Stroke.Weight != 4 {
		t.Fatal("paste didn't undo and redo in one step")
	}
	e.Select(locked.ID)
	e.PasteStyle()
	if e.CanPasteStyle() || e.Changes() != 3 {
		t.Fatal("locked selection should be a no-op")
	}
	e.Replace(model.NewDocument("Other"), "")
	if e.appearance != nil {
		t.Fatal("clipboard may retain stale document image references")
	}
}

func TestStyleClipboardTextAndBindings(t *testing.T) {
	e := newTestEditor()
	src, _ := e.Insert(nil, -1, NewNode(model.TypeText))
	src.Text.Style.FontSize = 30
	src.Text.Style.FontWeight = 600
	dst := NewNode(model.TypeText)
	dst.Text.AutoResize = model.TextFixed
	dst.Text.Characters = "Keep me"
	dst.Text.StyleID, dst.FillStyleID, dst.EffectStyleID = "title", "bg", "shadow"
	dst.Bindings = map[string]string{model.BindWidth: "width", model.BindText: "content", model.BindFontSize: "size", model.BindFill: "red", model.BindOpacity: "muted"}
	e.Insert(nil, -1, dst)
	e.Select(src.ID)
	e.CopyStyle()
	e.Select(dst.ID)
	e.PasteStyle()
	if dst.Text.Style != src.Text.Style || dst.Text.AutoResize != model.TextFixed || dst.Text.Characters != "Keep me" || dst.W != 100 {
		t.Fatalf("unexpected text result: %+v", dst.Text)
	}
	if dst.Text.StyleID != "" || dst.FillStyleID != "" || dst.EffectStyleID != "" ||
		!reflect.DeepEqual(dst.Bindings, map[string]string{model.BindWidth: "width", model.BindText: "content"}) {
		t.Fatalf("stale references or removed unrelated binding: %+v", dst.Bindings)
	}
	e.Undo()
	if dst.Text.StyleID != "title" || len(dst.Bindings) != 5 {
		t.Fatal("undo failed to restore style links and bindings")
	}
}

func TestStyleClipboardOpenPathsAndInstances(t *testing.T) {
	e := newTestEditor()
	src, _ := e.Insert(nil, -1, NewNode(model.TypeRectangle))
	src.CornerRadius = 12
	src.Fills[0].Color = model.Black
	comp, _ := e.Insert(nil, -1, NewNode(model.TypeComponent))
	child, _ := e.Insert(comp, -1, NewNode(model.TypeRectangle))
	inst, err := e.CreateInstance(comp.ID, nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	line, _ := e.Insert(nil, -1, NewNode(model.TypeLine))
	e.Select(src.ID)
	e.CopyStyle()
	e.Select(inst.ID, inst.Children[0].ID, line.ID)
	e.PasteStyle()
	if len(line.Strokes) != 1 || line.Stroke.Weight != 1 || len(line.Fills) != 0 {
		t.Fatal("pasting a fill-only style hid the line")
	}
	e.Update(child.ID, func(n *model.Node) { n.Fills[0].Color = model.White }, "fills")
	if inst.CornerRadius != 12 || inst.Children[0].Fills[0].Color != model.Black {
		t.Fatal("component sync lost instance overrides")
	}
	inst.Locked = true
	e.Select(inst.Children[0].ID)
	if e.CanPasteStyle() {
		t.Fatal("locked ancestor should prevent edits")
	}
}

func TestPasteStyle10K(t *testing.T) {
	if testing.Short() {
		t.Skip("bulk edit stress test")
	}
	e, ids := selectionFixture(10001)
	source := e.Node(ids[0])
	source.Fills = []model.Paint{model.LinearGradient(30, model.White, model.Black)}
	e.Select(source.ID)
	e.CopyStyle()
	e.Select(ids[1:]...)
	e.PasteStyle()
	check := func(want model.PaintType) {
		t.Helper()
		if e.SelectionCount() != 10000 || len(e.LastChange().Nodes) != 10000 {
			t.Fatal("bulk edit missed layers or lost the selection")
		}
		for _, id := range ids[1:] {
			if e.Node(id).Fills[0].Type != want || !e.IsSelected(id) {
				t.Fatalf("lost layer %s during bulk edit", id)
			}
		}
	}
	check(model.PaintLinear)
	e.Undo()
	check(model.PaintSolid)
	e.Redo()
	check(model.PaintLinear)
}

func TestPasteStyleDetachesBoundColor(t *testing.T) {
	e, ids := selectionFixture(2)
	collection := e.CreateCollection("Theme")
	v, err := e.CreateVariable(collection.ID, "accent", model.VarColor, map[string]string{"Default": "#ee1122"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Bind(ids[1], model.BindFill, v.ID); err != nil {
		t.Fatal(err)
	}
	e.Select(ids[0])
	e.CopyStyle()
	e.Select(ids[1])
	e.PasteStyle()
	if err := e.SetVariableValue(v.ID, "Default", "#0000ff"); err != nil {
		t.Fatal(err)
	}
	if e.Node(ids[1]).Fills[0].Color != e.Node(ids[0]).Fills[0].Color {
		t.Fatal("bound variable overrode pasted color")
	}
}
