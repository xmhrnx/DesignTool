package tools

import (
	"gioui.org/io/pointer"

	"designtool/internal/geom"
	"designtool/internal/hittest"
	"designtool/internal/model"
)

// connectorTool drags a connector from one layer (or point) to another.
type connectorTool struct {
	env   Env
	node  *model.Node
	start geom.Vec
	far   bool
}

func (t *connectorTool) Press(p Pointer) {
	e := t.env.Editor()
	t.start, t.far = p.Doc, false
	e.Begin("Connect")
	n, err := e.AddConnector(t.end(p.Doc), model.ConnectorEnd{At: p.Doc}, p.Shift)
	if err != nil {
		e.Commit()
		return
	}
	t.node = n
}

func (t *connectorTool) Drag(p Pointer) {
	if t.node == nil {
		return
	}
	if p.Doc.Dist(t.start)*t.env.Viewport().Zoom > 4 {
		t.far = true
	}
	end := t.end(p.Doc)
	t.env.Feedback().Hover = t.env.Editor().Node(end.NodeID)
	t.env.Editor().SetConnectorEnd(t.node.ID, true, end)
	t.env.Editor().Flush()
}

func (t *connectorTool) Release(p Pointer) {
	if t.node == nil {
		return
	}
	e := t.env.Editor()
	if !t.far {
		e.Delete(t.node.ID)
	}
	e.Commit()
	t.node = nil
	t.env.Feedback().Hover = nil
	t.env.SetTool(Select)
}

func (t *connectorTool) Move(p Pointer) {
	t.env.Feedback().Hover = t.env.Editor().Node(t.end(p.Doc).NodeID)
}

func (t *connectorTool) Cancel() {
	if t.node != nil {
		t.env.Editor().Delete(t.node.ID)
		t.env.Editor().Commit()
		t.node = nil
	}
	t.env.Feedback().Hover = nil
}

func (t *connectorTool) Cursor(Pointer) pointer.Cursor { return pointer.CursorCrosshair }

// end attaches to the layer under p (a sticky note as a whole), or
// stays a free point.
func (t *connectorTool) end(p geom.Vec) model.ConnectorEnd {
	path := hittest.Path(t.env.Editor().Page(), p, 0)
	for _, n := range path {
		if n.IsSticky() {
			return model.ConnectorEnd{NodeID: n.ID, At: p}
		}
	}
	hit := hittest.At(t.env.Editor().Page(), p, hittest.Options{})
	if hit == nil || hit.Connector != nil || (t.node != nil && hit == t.node) {
		return model.ConnectorEnd{At: p}
	}
	return model.ConnectorEnd{NodeID: hit.ID, At: p}
}
