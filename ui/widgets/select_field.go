package widgets

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/components/dropdown"

	"designtool/ui/theme"
)

// SelectField picks one of a fixed set of values. Create it once.
type SelectField struct {
	sel    *dropdown.Select
	values []string
	get    func() string
}

// NewSelectField shows labels for values; get returns the current value
// and set applies a choice.
func NewSelectField(labels, values []string, get func() string, set func(string)) *SelectField {
	f := &SelectField{values: values, get: get}
	st := theme.Field
	st.Padding = giode.SymmetricInset(8, 5)
	f.sel = giode.Input.Select(st, labels...)
	f.sel.OnChange(func(i int) {
		if i >= 0 && i < len(values) {
			set(values[i])
		}
	})
	return f
}

// Layout draws the field.
func (f *SelectField) Layout(gtx giode.Context) giode.Dimensions {
	if !f.sel.Opened() {
		cur := f.get()
		for i, v := range f.values {
			if v == cur && f.sel.Selected() != i {
				f.sel.SetSelected(i)
			}
		}
	}
	return f.sel.Layout(gtx)
}
