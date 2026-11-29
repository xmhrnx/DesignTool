package editor

import "designtool/internal/model"

// SetFlowStarts replaces a page's prototype entry points.
func (e *Editor) SetFlowStarts(pageID string, flows []model.FlowStart) {
	p := e.Doc.Page(pageID)
	if p == nil {
		return
	}
	e.Do("Flow starts", func() {
		e.touchPage(p)
		p.FlowStarts = flows
	})
}
