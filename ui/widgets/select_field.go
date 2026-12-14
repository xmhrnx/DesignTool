package widgets

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"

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
	f.sel = theme.Select(labels...)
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
