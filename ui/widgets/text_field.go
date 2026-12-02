package widgets

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/input"

	"designtool/ui/theme"
)

// TextField edits a string that applies on Enter or when focus leaves.
// Create it once.
type TextField struct {
	in  *input.Input
	get func() string
	set func(string)
}

// NewTextField returns a field.
func NewTextField(placeholder string, get func() string, set func(string)) *TextField {
	f := &TextField{get: get, set: set}
	f.in = giode.Input.Text(placeholder, theme.Field).Label(placeholder)
	f.in.Submit(func(string) { f.apply() }).OnBlur(f.apply)
	return f
}

func (f *TextField) apply() {
	if t := f.in.Text(); t != f.get() {
		f.set(t)
	}
}

// Input returns the underlying field.
func (f *TextField) Input() *input.Input { return f.in }

// Layout draws the field.
func (f *TextField) Layout(gtx giode.Context) giode.Dimensions {
	if !f.in.Focused() {
		if v := f.get(); f.in.Text() != v {
			f.in.SetText(v)
		}
	}
	return f.in.Layout(gtx)
}
