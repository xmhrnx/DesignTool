package editor

import (
	"testing"

	"designtool/internal/geom"
	"designtool/internal/model"
)

func newTestEditor() *Editor { return New(model.NewDocument("Test")) }

func TestInsertUndoRedo(t *testing.T) {
	e := newTestEditor()
	r := NewNode(model.TypeRectangle)
	if _, err := e.Insert(nil, -1, r); err != nil {
		t.Fatal(err)
	}
	if len(e.Page().Children) != 1 || e.Node(r.ID) == nil {
		t.Fatal("insert failed")
	}
	e.Undo()
	if len(e.Page().Children) != 0 || e.Node(r.ID) != nil {
		t.Fatal("undo didn't remove the layer")
	}
	e.Redo()
	if len(e.Page().Children) != 1 || e.Node(r.ID) == nil {
		t.Fatal("redo didn't restore the layer")
	}
}

func TestPatchAndUndo(t *testing.T) {
	e := newTestEditor()
	r, _ := e.Insert(nil, -1, NewNode(model.TypeRectangle))
	if err := e.ApplyPatch(r.ID, Patch{"x": 40, "fills": []any{map[string]any{"type": "SOLID", "color": "#ff0000"}}}); err != nil {
		t.Fatal(err)
	}
	if r.X != 40 || r.Fills[0].Color.Hex() != "#ff0000" {
		t.Fatalf("patch not applied: %+v", r)
	}
	e.Undo()
	if r.X != 0 || r.Fills[0].Color.Hex() != "#d9d9d9" {
		t.Fatalf("undo didn't restore: x=%v fill=%s", r.X, r.Fills[0].Color.Hex())
	}
}

func TestAutoLayoutHug(t *testing.T) {
	e := newTestEditor()
	f := NewNode(model.TypeFrame)
	f.Layout = &model.AutoLayout{Mode: model.LayoutHorizontal, Gap: 10, Padding: model.UniformPadding(8)}
	f.LayoutChild.SizingH, f.LayoutChild.SizingV = model.SizingHug, model.SizingHug
	e.Insert(nil, -1, f)
	a, b := NewNode(model.TypeRectangle), NewNode(model.TypeRectangle)
	a.W, a.H, b.W, b.H = 50, 20, 30, 40
	e.Insert(f, -1, a)
	e.Insert(f, -1, b)
	if f.W != 8+50+10+30+8 || f.H != 8+40+8 {
		t.Fatalf("hug size = %vx%v", f.W, f.H)
	}
	if b.X != 8+50+10 || a.Y != 8 {
		t.Fatalf("positions a=%v,%v b=%v,%v", a.X, a.Y, b.X, b.Y)
	}
}

func TestGroupUngroup(t *testing.T) {
	e := newTestEditor()
	a, _ := e.Insert(nil, -1, &model.Node{Type: model.TypeRectangle, X: 10, Y: 10, W: 10, H: 10})
	b, _ := e.Insert(nil, -1, &model.Node{Type: model.TypeRectangle, X: 50, Y: 40, W: 10, H: 10})
	e.Select(a.ID, b.ID)
	g, err := e.Group(false)
	if err != nil {
		t.Fatal(err)
	}
	if g.X != 10 || g.Y != 10 || g.W != 50 || g.H != 40 {
		t.Fatalf("group box %+v", g.Bounds())
	}
	if wb := b.WorldBounds(); wb.X != 50 || wb.Y != 40 {
		t.Fatalf("child moved: %+v", wb)
	}
	e.Ungroup()
	if len(e.Page().Children) != 2 || b.Parent() != nil || b.X != 50 {
		t.Fatalf("ungroup failed: %d children, b.x=%v", len(e.Page().Children), b.X)
	}
}

func TestInstanceFollowsComponentKeepingOverrides(t *testing.T) {
	e := newTestEditor()
	f, _ := e.Insert(nil, -1, NewNode(model.TypeFrame))
	label := NewNode(model.TypeText)
	label.Text.Characters = "Button"
	e.Insert(f, -1, label)
	e.Select(f.ID)
	comp, err := e.CreateComponent()
	if err != nil {
		t.Fatal(err)
	}
	inst, err := e.CreateInstance(comp.ID, nil, 300, 0)
	if err != nil {
		t.Fatal(err)
	}
	child := inst.Children[0]
	if child.Text.Characters != "Button" {
		t.Fatal("instance didn't copy text")
	}
	e.ApplyPatch(child.ID, Patch{"text": map[string]any{"characters": "Buy", "style": map[string]any{"fontSize": 16}}})
	e.ApplyPatch(comp.ID, Patch{"fills": []any{map[string]any{"type": "SOLID", "color": "#00ff00"}}})
	e.ApplyPatch(label.ID, Patch{"x": 12})
	child = e.Node(inst.ID + "/" + label.ID)
	if inst.Fills[0].Color.Hex() != "#00ff00" {
		t.Fatal("instance didn't follow component fill")
	}
	if child.X != 12 || child.Text.Characters != "Buy" {
		t.Fatalf("override lost or change missed: x=%v text=%q", child.X, child.Text.Characters)
	}
}

func TestVariablesModes(t *testing.T) {
	e := newTestEditor()
	c := e.CreateCollection("Theme", "Light", "Dark")
	v, err := e.CreateVariable(c.ID, "bg", model.VarColor, map[string]string{"Light": "#ffffff", "Dark": "#000000"})
	if err != nil {
		t.Fatal(err)
	}
	f, _ := e.Insert(nil, -1, NewNode(model.TypeFrame))
	if err := e.Bind(f.ID, model.BindFill, v.ID); err != nil {
		t.Fatal(err)
	}
	if f.Fills[0].Color.Hex() != "#ffffff" {
		t.Fatalf("light fill = %s", f.Fills[0].Color.Hex())
	}
	e.SetNodeMode(f.ID, c.ID, "Dark")
	if f.Fills[0].Color.Hex() != "#000000" {
		t.Fatalf("dark fill = %s", f.Fills[0].Color.Hex())
	}
}

func TestConstraintsOnResize(t *testing.T) {
	e := newTestEditor()
	f, _ := e.Insert(nil, -1, &model.Node{Type: model.TypeFrame, W: 100, H: 100})
	c, _ := e.Insert(f, -1, &model.Node{Type: model.TypeRectangle, X: 80, Y: 10, W: 10, H: 10,
		Constraints: model.Constraints{H: model.ConstraintEnd}})
	e.SetBounds(f.ID, geom.R(0, 0, 200, 100))
	if c.X != 180 {
		t.Fatalf("right-pinned child x = %v", c.X)
	}
}

func TestReplaceDropsOpenGesture(t *testing.T) {
	e := newTestEditor()
	e.Begin("gesture")
	e.RenameDocument("Old")
	if err := e.ApplyRemote(Change{DocumentName: "Queued"}); err != nil {
		t.Fatal(err)
	}
	e.Replace(model.NewDocument("New"), "")
	e.Commit()
	if e.Doc.Name != "New" || e.Dirty || e.InTransaction() {
		t.Fatal("editing the old document changed the replacement")
	}
}
