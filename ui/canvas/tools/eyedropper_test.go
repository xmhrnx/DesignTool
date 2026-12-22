package tools

import (
	"testing"

	"designtool/internal/editor"
	"designtool/internal/geom"
	"designtool/internal/model"
	"designtool/ui/canvas/viewport"
)

type colorEnv struct {
	Env
	ed      *editor.Editor
	tool    Kind
	color   model.Color
	applied bool
	err     error
}

func (env *colorEnv) Editor() *editor.Editor       { return env.ed }
func (env *colorEnv) Viewport() *viewport.Viewport { return viewport.New() }
func (env *colorEnv) SetTool(k Kind)               { env.tool = k }
func (env *colorEnv) Background() model.Color      { return model.Black }
func (env *colorEnv) ColorPicked(c model.Color, applied bool, err error) {
	env.color, env.applied, env.err = c, applied, err
}

func TestEyedropper(t *testing.T) {
	doc := model.NewDocument("pick")
	source := &model.Node{ID: "source", Type: model.TypeRectangle, W: 20, H: 20, Fills: []model.Paint{model.SolidHex("#ffaaff")}}
	target := &model.Node{ID: "target", Type: model.TypeRectangle, SourceID: "master", X: 30, W: 20, H: 20, FillStyleID: "style", Bindings: map[string]string{model.BindFill: "a", model.BindWidth: "b"}, Fills: []model.Paint{model.Solid(model.White)}}
	line := &model.Node{ID: "line", Type: model.TypeLine, X: 30, W: 20, Stroke: model.Stroke{Weight: 5}}
	locked := &model.Node{ID: "locked", Type: model.TypeRectangle}
	parent := &model.Node{ID: "parent", Type: model.TypeGroup, Locked: true, Children: []*model.Node{locked}}
	doc.Pages[0].Children = []*model.Node{source, target, line, parent}
	doc.Reindex()
	ed := editor.New(doc)
	env := &colorEnv{ed: ed}
	press := func(x float64) {
		t.Helper()
		env.tool = Eyedropper
		New(Eyedropper, env).Press(Pointer{Doc: geom.Vec{X: x, Y: 9}})
		if env.err != nil || env.tool != Select {
			t.Fatalf("got %v and tool %s", env.err, env.tool)
		}
	}
	press(-50)
	if env.color != model.Black || env.applied || ed.Dirty {
		t.Fatal("sampling the background should not edit the page")
	}
	ed.Select(locked.ID)
	press(10)
	if env.applied || ed.Dirty {
		t.Fatal("editing a locked subtree")
	}
	ed.Select(target.ID, line.ID, locked.ID)
	press(10)
	if !env.applied || env.color != source.Fills[0].Color || target.Fills[0].Color != env.color || line.Strokes[0].Color != env.color {
		t.Fatal("sample did not reach both targets")
	}
	if target.FillStyleID != "" || target.Bindings[model.BindFill] != "" || target.Bindings[model.BindWidth] != "b" || !target.IsOverridden("fills") || !target.IsOverridden("bindings") {
		t.Fatal("bad override or binding state")
	}
	if line.Stroke.Weight != 5 || len(locked.Fills) != 0 {
		t.Fatal("changed stroke weight or locked node")
	}
	ed.Undo()
	if len(line.Strokes) != 0 || target.FillStyleID != "style" || target.Bindings[model.BindFill] != "a" || target.Fills[0].Color != model.White {
		t.Fatal("expected one-step history")
	}
}
