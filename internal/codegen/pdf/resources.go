package pdf

import (
	"fmt"

	"designtool/internal/codegen/pdf/writer"
)

// resources is the one resource dictionary shared by every page and
// form in the file. Names are assigned as resources are registered.
type resources struct {
	ref      writer.Ref
	ext      writer.Dict
	extNames map[extKey]string
	patterns writer.Dict
	shadings writer.Dict
	xobjects writer.Dict
}

// newResources reserves the shared resource dictionary in w.
func newResources(w *writer.Writer) *resources {
	return &resources{
		ref:      w.Alloc(),
		ext:      writer.Dict{},
		extNames: make(map[extKey]string),
		patterns: writer.Dict{},
		shadings: writer.Dict{},
		xobjects: writer.Dict{},
	}
}

// extGState returns the name of a (cached) graphics state with the given
// alphas and blend mode.
func (r *resources) extGState(k extKey) string {
	if name, ok := r.extNames[k]; ok {
		return name
	}
	d := writer.Dict{
		"Type": writer.Name("ExtGState"),
		"ca":   writer.Real(k.fillAlpha),
		"CA":   writer.Real(k.strokeAlpha),
	}
	if k.blend != "" {
		d["BM"] = writer.Name(k.blend)
	}
	name := r.addExtGState(d)
	r.extNames[k] = name
	return name
}

// addExtGState registers an uncached graphics state dictionary.
func (r *resources) addExtGState(d writer.Dict) string {
	name := fmt.Sprintf("GS%d", len(r.ext)+1)
	r.ext[name] = d
	return name
}

// pattern registers a pattern object and returns its name.
func (r *resources) pattern(ref writer.Ref) string {
	name := fmt.Sprintf("P%d", len(r.patterns)+1)
	r.patterns[name] = ref
	return name
}

// shading registers a shading object and returns its name.
func (r *resources) shading(ref writer.Ref) string {
	name := fmt.Sprintf("Sh%d", len(r.shadings)+1)
	r.shadings[name] = ref
	return name
}

// xobject registers an image or form XObject and returns its name.
func (r *resources) xobject(ref writer.Ref, prefix string) string {
	name := fmt.Sprintf("%s%d", prefix, len(r.xobjects)+1)
	r.xobjects[name] = ref
	return name
}

// write fills the reserved resource dictionary.
func (r *resources) write(w *writer.Writer, fonts writer.Dict) error {
	d := writer.Dict{
		"ProcSet": writer.Array{writer.Name("PDF"), writer.Name("Text"), writer.Name("ImageB"), writer.Name("ImageC")},
	}
	add := func(key string, v writer.Dict) {
		if len(v) > 0 {
			d[key] = v
		}
	}
	add("ExtGState", r.ext)
	add("Pattern", r.patterns)
	add("Shading", r.shadings)
	add("XObject", r.xobjects)
	add("Font", fonts)
	return w.Set(r.ref, d)
}
