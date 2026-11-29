package editor

import "designtool/internal/model"

// SetGuides replaces the current page's ruler guides.
func (e *Editor) SetGuides(guides []model.Guide) {
	p := e.Page()
	e.Do("Guides", func() {
		e.touchPage(p)
		p.Guides = append([]model.Guide(nil), guides...)
	})
}

// GuidesInProgress changes guides inside an open transaction, while a
// guide is being dragged.
func (e *Editor) GuidesInProgress(guides []model.Guide) {
	p := e.Page()
	e.touchPage(p)
	p.Guides = append([]model.Guide(nil), guides...)
	p.Touch(e.Doc.Bump())
}
