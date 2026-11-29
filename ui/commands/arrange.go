package commands

import (
	"designtool/internal/editor"
	"designtool/internal/geom/boolean"
)

func (r *Registry) arrangeCommands() {
	e, s := r.s.Editor, r.s
	g := "Arrange"
	r.add(&Command{ID: "arrange.group", Label: "Group", Group: g, Shortcut: "Mod+G", Icon: "group", Enabled: r.hasSelection,
		Run: func() {
			_, err := e.Group(false)
			s.Error(err)
		}})
	r.add(&Command{ID: "arrange.frame", Label: "Frame selection", Group: g, Shortcut: "Mod+Alt+G", Icon: "frame", Enabled: r.hasSelection,
		Run: func() {
			_, err := e.Group(true)
			s.Error(err)
		}})
	for _, b := range []struct {
		id, label, key string
		op             boolean.Op
	}{
		{"arrange.union", "Union selection", "Alt+Shift+U", boolean.Union},
		{"arrange.subtract", "Subtract selection", "Alt+Shift+S", boolean.Subtract},
		{"arrange.intersect", "Intersect selection", "Alt+Shift+I", boolean.Intersect},
		{"arrange.exclude", "Exclude selection", "Alt+Shift+X", boolean.Exclude},
	} {
		r.add(&Command{ID: b.id, Label: b.label, Group: g, Shortcut: b.key, Enabled: r.hasMany,
			Run: func() {
				_, err := e.Boolean(b.op)
				s.Error(err)
			}})
	}
	r.add(&Command{ID: "arrange.ungroup", Label: "Ungroup", Group: g, Shortcut: "Mod+Shift+G", Enabled: r.hasSelection, Run: e.Ungroup})
	order := []struct {
		id, label, key string
		z              editor.ZOrder
	}{
		{"arrange.forward", "Bring forward", "Mod+]", editor.BringForward},
		{"arrange.front", "Bring to front", "Mod+Shift+]", editor.BringToFront},
		{"arrange.backward", "Send backward", "Mod+[", editor.SendBackward},
		{"arrange.back", "Send to back", "Mod+Shift+[", editor.SendToBack},
	}
	for _, o := range order {
		z := o.z
		r.add(&Command{ID: o.id, Label: o.label, Group: g, Shortcut: o.key, Enabled: r.hasSelection, Run: func() { e.Reorder(z) }})
	}
	aligns := []struct {
		id, label, key, icon string
		a                    editor.Alignment
	}{
		{"align.left", "Align left", "Alt+A", "align-left", editor.AlignLeft},
		{"align.hcenter", "Align horizontal centers", "Alt+H", "align-hcenter", editor.AlignHCenter},
		{"align.right", "Align right", "Alt+D", "align-right", editor.AlignRight},
		{"align.top", "Align top", "Alt+W", "align-top", editor.AlignTop},
		{"align.vcenter", "Align vertical centers", "Alt+V", "align-vcenter", editor.AlignVCenter},
		{"align.bottom", "Align bottom", "Alt+S", "align-bottom", editor.AlignBottom},
		{"align.distH", "Distribute horizontally", "Alt+Shift+H", "distribute-h", editor.DistributeH},
		{"align.distV", "Distribute vertically", "Alt+Shift+V", "distribute-v", editor.DistributeV},
	}
	for _, a := range aligns {
		al := a.a
		r.add(&Command{ID: a.id, Label: a.label, Group: g, Shortcut: a.key, Icon: a.icon, Enabled: r.hasSelection, Run: func() { e.Align(al) }})
	}
	r.add(&Command{ID: "arrange.flipH", Label: "Flip horizontal", Group: g, Shortcut: "Shift+H", Icon: "flip-h", Enabled: r.hasSelection, Run: func() { e.Flip(true) }})
	r.add(&Command{ID: "arrange.flipV", Label: "Flip vertical", Group: g, Shortcut: "Shift+V", Icon: "flip-v", Enabled: r.hasSelection, Run: func() { e.Flip(false) }})
	r.add(&Command{ID: "arrange.lock", Label: "Lock / unlock", Group: g, Shortcut: "Mod+Shift+L", Icon: "lock", Enabled: r.hasSelection, Run: func() { toggleLock(e) }})
	r.add(&Command{ID: "arrange.hide", Label: "Show / hide", Group: g, Shortcut: "Mod+Shift+H", Icon: "eye", Enabled: r.hasSelection, Run: func() { toggleHide(e) }})
}
