package editor

import (
	"fmt"
	"maps"
	"slices"

	"designtool/internal/model"
)

// CombineAsVariants puts the selected components in a component set,
// naming each variant.
func (e *Editor) CombineAsVariants() (*model.Node, error) {
	sel := e.TopLevelSelection()
	for _, n := range sel {
		if n.Type != model.TypeComponent {
			return nil, fmt.Errorf("select only components to combine")
		}
	}
	if len(sel) < 2 {
		return nil, fmt.Errorf("select two or more components")
	}
	e.Begin("Combine as variants")
	defer e.Commit()
	set, err := e.Group(true)
	if err != nil {
		return nil, err
	}
	for i, n := range sel {
		if len(n.VariantProps) == 0 {
			e.touch(n)
			n.VariantProps = map[string]string{"Variant": fmt.Sprintf("%d", i+1)}
			if i == 0 {
				n.VariantProps["Variant"] = "Default"
			}
		}
	}
	e.touch(set)
	set.Type = model.TypeComponentSet
	def := NewNode(model.TypeComponentSet)
	set.Strokes, set.Stroke, set.CornerRadius = def.Strokes, def.Stroke, def.CornerRadius
	set.Name = sel[0].Name
	set.Layout = &model.AutoLayout{Mode: model.LayoutHorizontal, Gap: 24, Padding: model.UniformPadding(24), Wrap: true}
	set.LayoutChild.SizingH, set.LayoutChild.SizingV = model.SizingHug, model.SizingHug
	return set, nil
}

// SetVariant switches an instance to the variant with prop = value.
func (e *Editor) SetVariant(instID, prop, value string) error {
	inst := e.Doc.Node(instID)
	if inst == nil || inst.Type != model.TypeInstance {
		return fmt.Errorf("instance %q not found", instID)
	}
	comp := e.Doc.Node(inst.ComponentID)
	if comp == nil || comp.Parent() == nil || comp.Parent().Type != model.TypeComponentSet {
		return fmt.Errorf("instance has no variants")
	}
	want := make(map[string]string, len(comp.VariantProps)+1)
	maps.Copy(want, comp.VariantProps)
	want[prop] = value
	for _, v := range comp.Parent().Children {
		if v.Type == model.TypeComponent && maps.Equal(v.VariantProps, want) {
			e.Do("Switch variant", func() {
				e.touch(inst)
				if inst.SourceID == comp.ID {
					inst.SourceID = v.ID
				}
				inst.ComponentID = v.ID
				e.syncInstance(inst)
			})
			return nil
		}
	}
	return fmt.Errorf("no variant with %s=%s", prop, value)
}

// VariantOptions lists the variant properties of an instance's
// component set and the values each takes.
func (e *Editor) VariantOptions(instID string) map[string][]string {
	inst := e.Doc.Node(instID)
	if inst == nil {
		return nil
	}
	comp := e.Doc.Node(inst.ComponentID)
	if comp == nil || comp.Parent() == nil || comp.Parent().Type != model.TypeComponentSet {
		return nil
	}
	out := map[string][]string{}
	seen := map[[2]string]bool{}
	for _, v := range comp.Parent().Children {
		for k, val := range v.VariantProps {
			pair := [2]string{k, val}
			if !seen[pair] {
				seen[pair] = true
				out[k] = append(out[k], val)
			}
		}
	}
	for k := range out {
		slices.Sort(out[k])
	}
	return out
}
