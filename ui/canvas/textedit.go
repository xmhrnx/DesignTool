package canvas

import (
	"image"
	"math"
	"strconv"

	"gioui.org/io/key"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/input"
	"github.com/xmhrnx/giode/ui/styles/properties"

	"designtool/internal/model"
)

// textEditor edits a text layer in place with a text field laid over
// it, matching its size and color at the current zoom.
type textEditor struct {
	c       *Canvas
	field   *input.Input
	editing *model.Node
	styled  [3]float64 // zoom, size, width the field was styled for
}

func newTextEditor(c *Canvas) *textEditor {
	t := &textEditor{c: c}
	t.field = giode.Input.Text("").Multiline(true).SubmitOn(giode.SubmitNever).Label("Text layer")
	t.field.OnChange(t.changed)
	t.field.OnBlur(func() {
		if t.editing != nil {
			t.finish()
		}
	})
	t.field.OnKeys(func(e key.Event) {
		if e.State == key.Press {
			t.finish()
		}
	}, key.NameEscape)
	return t
}

// start begins editing n.
func (t *textEditor) start(n *model.Node) {
	if n == nil || n.Text == nil || n.Locked {
		return
	}
	if t.editing != nil {
		t.finish()
	}
	t.editing = n
	t.c.ed.Begin("Edit text")
	t.field.SetText(n.Text.Characters)
	t.field.Focus()
	if n.Text.Characters != "" {
		t.field.SelectAll()
	}
	t.styled = [3]float64{}
}

// changed writes typed text into the layer.
func (t *textEditor) changed(s string) {
	n := t.editing
	if n == nil {
		return
	}
	ed := t.c.ed
	ed.Update(n.ID, func(n *model.Node) {
		n.Text.Characters = s
		if n.Data["customName"] == "" {
			n.Name = autoName(s)
		}
	}, "text")
	ed.Flush()
}

// finish ends editing, deleting the layer when it was left empty.
func (t *textEditor) finish() {
	n := t.editing
	if n == nil {
		return
	}
	t.editing = nil
	ed := t.c.ed
	if n.Text != nil && n.Text.Characters == "" {
		ed.Delete(n.ID)
	}
	ed.Commit()
	t.field.Blur()
}

// layout places the field over the layer.
func (t *textEditor) layout(gtx giode.Context) {
	n := t.editing
	if n == nil {
		return
	}
	if t.c.ed.Doc.Node(n.ID) != n {
		t.editing = nil
		t.c.ed.Commit()
		return
	}
	vp := t.c.vp
	origin := vp.ToScreen(n.WorldTransform().Apply(n.Bounds().Min().Sub(n.Bounds().Min())))
	st := n.Text.Style
	size := st.EffectiveSize() * vp.Zoom
	width := math.Max(n.W*vp.Zoom, 24) + 8
	if n.Text.AutoResize == model.TextAutoWidth || n.Text.AutoResize == "" {
		width = math.Max(width, 160)
	}
	if want := [3]float64{vp.Zoom, size, width}; want != t.styled {
		t.styled = want
		color := "#000000"
		if len(n.Fills) > 0 {
			color = n.Fills[0].Color.Hex()
		}
		t.field.Styles(giode.Styles{
			FontSize: unit.Sp(size), Color: color, Background: "transparent",
			BorderColor: "transparent", Padding: giode.NoInset, Width: properties.Width(width),
			LineHeight: properties.LineHeight(st.EffectiveLineHeight() * vp.Zoom),
			FontWeight: properties.FontWeight(strconv.Itoa(st.EffectiveWeight())),
		})
	}
	off := op.Offset(image.Pt(int(origin.X), int(origin.Y))).Push(gtx.Ops)
	g := gtx
	g.Constraints.Min = image.Point{}
	t.field.Layout(g)
	off.Pop()
}

func autoName(s string) string {
	r := []rune(s)
	for i, c := range r {
		if c == '\n' {
			r = r[:i]
			break
		}
	}
	if len(r) > 32 {
		r = append(r[:32], '…')
	}
	if len(r) == 0 {
		return "Text"
	}
	return string(r)
}
