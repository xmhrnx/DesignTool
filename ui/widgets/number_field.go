package widgets

import (
	"unicode/utf8"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/input"

	"designtool/ui/theme"
)

// NumberField edits a number. Its label scrubs the value when dragged
// sideways; the field takes numbers and simple math ("120+16", "*2").
// It shows "Mixed" when the selection disagrees. Create it once.
type NumberField struct {
	in       *input.Input
	label    *giode.PressableElement
	text     string
	get      func() (float64, bool)
	set      func(float64)
	decimals int
	scrub    float64
	min      *float64
}

// NewNumberField returns a field; get reports the value and whether
// there is a single one, set applies a new one.
func NewNumberField(label string, get func() (float64, bool), set func(float64)) *NumberField {
	f := &NumberField{text: label, get: get, set: set, decimals: 2}
	f.in = giode.Input.Text("", theme.Field).Label(label)
	f.in.Submit(func(string) { f.apply() }).OnBlur(f.apply)
	f.label = giode.Pressable(f.labelView).Label(label + " scrub").DragThreshold(1).
		OnDragStart(func(giode.DragEvent) { f.scrub, _ = f.get() }).
		OnDragMove(func(e giode.DragEvent) {
			step := 1.0
			if e.Modifiers&giode.KeyModShift != 0 {
				step = 10
			}
			f.commit(f.scrub + float64(int(e.DeltaDp.X/2))*step)
		})
	return f
}

// Min clamps values at m.
func (f *NumberField) Min(m float64) *NumberField {
	f.min = &m
	return f
}

// Decimals sets how many decimals show.
func (f *NumberField) Decimals(d int) *NumberField {
	f.decimals = d
	return f
}

func (f *NumberField) labelView(s giode.PressState) giode.Element {
	col := "theme.muted"
	if s.Hovered || s.Dragging {
		col = "theme.text"
	}
	st := giode.Styles{Width: 18, Height: 26, Align: giode.AlignCenter, Cursor: giode.CursorEWResize}
	if utf8.RuneCountInString(f.text) > 2 {
		st.Width = 28
	}
	return giode.Box(st,
		giode.Text(f.text, giode.Styles{Color: col, FontSize: theme.FontSmall}))
}

// apply parses the typed text and sets it.
func (f *NumberField) apply() {
	cur, _ := f.get()
	v, ok := evalNumber(f.in.Text(), cur)
	if !ok {
		f.sync(true)
		return
	}
	f.commit(v)
}

func (f *NumberField) commit(v float64) {
	if f.min != nil && v < *f.min {
		v = *f.min
	}
	f.set(v)
	f.sync(true)
}

// sync shows the current value unless the user is typing.
func (f *NumberField) sync(force bool) {
	if f.in.Focused() && !force {
		return
	}
	text := "Mixed"
	if v, ok := f.get(); ok {
		text = formatNumber(v, f.decimals)
	}
	if f.in.Text() != text {
		f.in.SetText(text)
	}
}

// Layout draws the field.
func (f *NumberField) Layout(gtx giode.Context) giode.Dimensions {
	f.sync(false)
	return giode.Row(giode.Styles{Width: -1, Align: giode.AlignCenter, Gap: 2, Wrap: giode.WrapNoWrap},
		f.label, giode.Box(giode.Styles{FlexGrow: 1}, f.in)).Layout(gtx)
}
