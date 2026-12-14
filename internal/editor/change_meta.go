package editor

import (
	"designtool/internal/model"
)

// applyMeta updates variables, styles and comments.
func (e *Editor) applyMeta(c Change) {
	d := e.Doc
	gone := map[string]bool{}
	for _, id := range c.DeletedMeta {
		gone[id] = true
	}
	d.Collections = upsert(d.Collections, c.Collections, gone, func(x *model.VariableCollection) string { return x.ID },
		func(x *model.VariableCollection) *model.VariableCollection {
			y := *x
			y.Modes = append([]model.VariableMode(nil), x.Modes...)
			return &y
		})
	d.Variables = upsert(d.Variables, c.Variables, gone, func(x *model.Variable) string { return x.ID },
		func(x *model.Variable) *model.Variable {
			y := *x
			y.Values = map[string]model.Value{}
			for k, v := range x.Values {
				y.Values[k] = v
			}
			return &y
		})
	d.Styles = upsert(d.Styles, c.Styles, gone, func(x *model.Style) string { return x.ID },
		func(x *model.Style) *model.Style { y := *x; return &y })
	d.Versions = upsert(d.Versions, c.Versions, gone, func(x *model.Version) string { return x.ID },
		func(x *model.Version) *model.Version { y := *x; return &y })
	for _, t := range c.Threads {
		if cur := d.Thread(t.ID); cur != nil {
			mergeThread(cur, t)
		} else if !gone[t.ID] {
			d.Comments = append(d.Comments, t.Clone())
		}
	}
	if len(gone) > 0 {
		out := d.Comments[:0:0]
		for _, t := range d.Comments {
			if !gone[t.ID] {
				out = append(out, t)
			}
		}
		d.Comments = out
	}
	for k, v := range c.Images {
		if d.Images == nil {
			d.Images = map[string][]byte{}
		}
		d.Images[k] = v
	}
	if c.DocumentName != "" {
		d.Name = c.DocumentName
	}
}

// mergeThread takes the incoming thread's fields and the union of both
// threads' messages, so concurrent replies all survive.
func mergeThread(cur, in *model.Thread) {
	have := map[string]int{}
	for i, m := range cur.Messages {
		have[m.ID] = i
	}
	msgs := append([]model.Message(nil), cur.Messages...)
	for _, m := range in.Messages {
		if i, ok := have[m.ID]; ok {
			msgs[i] = m
		} else {
			msgs = append(msgs, m)
		}
	}
	c := in.Clone()
	c.Messages = msgs
	*cur = *c
}

// upsert replaces items by ID, appends new ones and drops deleted ones.
func upsert[T any](list, in []T, gone map[string]bool, id func(T) string, clone func(T) T) []T {
	idx := map[string]int{}
	out := make([]T, 0, len(list)+len(in))
	for _, x := range list {
		if !gone[id(x)] {
			idx[id(x)] = len(out)
			out = append(out, x)
		}
	}
	for _, x := range in {
		if i, ok := idx[id(x)]; ok {
			out[i] = clone(x)
		} else if !gone[id(x)] {
			idx[id(x)] = len(out)
			out = append(out, clone(x))
		}
	}
	return out
}
