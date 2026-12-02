package widgets

import (
	"strings"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/colorpicker"
	"github.com/xmhrnx/giode/ui/components/input"

	"designtool/internal/model"
	"designtool/ui/theme"
)

// ColorField edits a color: a swatch that opens a picker below the row,
// a hex field, and an opacity percentage. Create it once per color.
type ColorField struct {
	swatch  *giode.PressableElement
	hex     *input.Input
	alpha   *NumberField
	picker  *colorpicker.ColorPicker
	open    bool
	get     func() (model.Color, bool)
	set     func(model.Color)
	shown   string
	extra   []giode.Element
	palette func() []string
}

// NewColorField returns a field; get reports the color and whether
// there is a single one, set applies a new one.
func NewColorField(get func() (model.Color, bool), set func(model.Color)) *ColorField {
	f := &ColorField{get: get, set: set}
	f.swatch = giode.Pressable(f.swatchView).Label("Pick color").OnClick(func(giode.ClickEvent) {
		f.open = !f.open
		if f.open && f.palette != nil {
			f.picker.Presets(f.palette()...)
		}
	})
	st := theme.Field
	f.hex = giode.Input.Text("", st).Label("Hex color")
	f.hex.Submit(func(string) { f.applyHex() }).OnBlur(f.applyHex)
	f.alpha = NewNumberField("%", func() (float64, bool) {
		c, ok := f.get()
		return c.A * 100, ok
	}, func(v float64) {
		c, _ := f.get()
		c.A = max(0, min(100, v)) / 100
		f.set(c)
	}).Decimals(0)
	f.picker = giode.Input.Color("#000000").Presets(
		"#000000", "#ffffff", "#e5484d", "#f76b15", "#ffc53d", "#30a46c", "#12a594", "#0090ff", "#5546ff", "#8e4ec6",
	).OnChange(func(c string) {
		mc, err := model.ParseColor(c)
		if err != nil {
			return
		}
		cur, _ := f.get()
		mc.A = cur.A
		f.shown = mc.Hex()
		f.set(mc)
	})
	return f
}

// Palette sets where the picker's swatches come from (the document's
// colors), read each time it opens.
func (f *ColorField) Palette(fn func() []string) *ColorField {
	f.palette = fn
	return f
}

// Trailing adds elements after the opacity field (a remove button).
func (f *ColorField) Trailing(els ...giode.Element) *ColorField {
	f.extra = els
	return f
}

func (f *ColorField) applyHex() {
	t := strings.TrimSpace(f.hex.Text())
	if t == "" {
		return
	}
	if !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "rgb") {
		t = "#" + t
	}
	c, err := model.ParseColor(t)
	if err != nil {
		return
	}
	cur, _ := f.get()
	if len(strings.TrimPrefix(t, "#")) <= 6 {
		c.A = cur.A
	}
	f.set(c)
}

func (f *ColorField) swatchView(s giode.PressState) giode.Element {
	c, ok := f.get()
	fill := "transparent"
	if ok {
		fill = c.Opaque().Hex()
	}
	return giode.Box(giode.Styles{Width: 22, Height: 22, BorderRadius: 5, Background: fill,
		BorderWidth: 1, BorderColor: "theme.border", Cursor: giode.CursorPointer})
}

// Layout draws the field and, when open, the picker.
func (f *ColorField) Layout(gtx giode.Context) giode.Dimensions {
	c, ok := f.get()
	hex := "Mixed"
	if ok {
		hex = strings.TrimPrefix(strings.ToUpper(c.Opaque().Hex()), "#")
	}
	if !f.hex.Focused() && f.hex.Text() != hex {
		f.hex.SetText(hex)
	}
	if ok && f.shown != c.Opaque().Hex() {
		f.shown = c.Opaque().Hex()
		f.picker.SetValue(f.shown)
	}
	row := []giode.Element{f.swatch, giode.Box(giode.Styles{FlexGrow: 1}, f.hex), giode.Box(giode.Styles{Width: 64}, f.alpha)}
	row = append(row, f.extra...)
	kids := []giode.Element{giode.Row(giode.Styles{Width: -1, Gap: 6, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap}, row...)}
	if f.open {
		kids = append(kids, giode.Box(giode.Styles{Padding: giode.Inset{Top: 6}}, f.picker))
	}
	return giode.Stack(giode.Styles{Width: -1}, kids...).Layout(gtx)
}
