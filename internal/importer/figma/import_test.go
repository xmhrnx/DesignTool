package figma

import (
	"math"
	"strings"
	"testing"

	"designtool/internal/geom"
	"designtool/internal/model"
)

const fileFixture = `{
 "name": "Test File",
 "document": {"id": "0:0", "type": "DOCUMENT", "children": [
  {"id": "0:1", "type": "CANVAS", "name": "Page A", "backgroundColor": {"r": 0.9, "g": 0.9, "b": 0.9, "a": 1},
   "flowStartingPoints": [{"nodeId": "1:1", "name": "Flow 1"}],
   "children": [
    {"id": "1:1", "type": "FRAME", "name": "Card", "absoluteBoundingBox": {"x": 100, "y": 100, "width": 300, "height": 200},
     "clipsContent": true, "fills": [{"type": "SOLID", "color": {"r": 1, "g": 1, "b": 1, "a": 1}}],
     "layoutMode": "VERTICAL", "itemSpacing": 8, "paddingLeft": 16, "paddingRight": 16, "paddingTop": 12, "paddingBottom": 12,
     "primaryAxisAlignItems": "SPACE_BETWEEN", "counterAxisAlignItems": "CENTER",
     "effects": [{"type": "DROP_SHADOW", "visible": true, "radius": 4, "color": {"r": 0, "g": 0, "b": 0, "a": 0.25}, "offset": {"x": 0, "y": 2}}],
     "styles": {"fill": "S:1"},
     "boundVariables": {"itemSpacing": {"type": "VARIABLE_ALIAS", "id": "VariableID:1"}},
     "children": [
      {"id": "1:2", "type": "TEXT", "name": "Title", "characters": "Hello",
       "absoluteBoundingBox": {"x": 116, "y": 112, "width": 80, "height": 24},
       "fills": [{"type": "SOLID", "color": {"r": 0, "g": 0, "b": 0, "a": 1}}],
       "style": {"fontFamily": "Inter", "fontWeight": 700, "fontSize": 20, "lineHeightPx": 24, "letterSpacing": 0.5,
         "textAlignHorizontal": "CENTER", "textAlignVertical": "TOP", "textCase": "UPPER", "textDecoration": "UNDERLINE",
         "textAutoResize": "WIDTH_AND_HEIGHT", "italic": true},
       "layoutSizingHorizontal": "FILL", "layoutSizingVertical": "HUG",
       "interactions": [{"trigger": {"type": "ON_CLICK"}, "actions": [{"type": "NODE", "destinationId": "2:1",
         "navigation": "NAVIGATE", "transition": {"type": "DISSOLVE", "duration": 0.3}}]}]},
      {"id": "1:3", "type": "RECTANGLE", "name": "Tilted", "layoutPositioning": "ABSOLUTE",
       "absoluteBoundingBox": {"x": 95, "y": 130, "width": 111.60254037844386, "height": 93.30127018922192},
       "relativeTransform": [[0.8660254037844387, -0.5, 20], [0.5, 0.8660254037844387, 30]],
       "size": {"x": 100, "y": 50},
       "constraints": {"vertical": "TOP_BOTTOM", "horizontal": "CENTER"},
       "fills": [
         {"type": "GRADIENT_LINEAR", "gradientHandlePositions": [{"x": 0, "y": 0}, {"x": 1, "y": 0}, {"x": 0, "y": 1}],
          "gradientStops": [{"position": 0, "color": {"r": 1, "g": 0, "b": 0, "a": 1}}, {"position": 1, "color": {"r": 0, "g": 0, "b": 1, "a": 1}}]},
         {"type": "IMAGE", "imageRef": "abc", "scaleMode": "FILL"}],
       "strokes": [{"type": "SOLID", "color": {"r": 0, "g": 0, "b": 0, "a": 1}, "opacity": 0.5}],
       "strokeWeight": 2, "strokeAlign": "OUTSIDE", "strokeDashes": [4, 2],
       "rectangleCornerRadii": [4, 4, 0, 0]}
     ]},
    {"id": "2:1", "type": "COMPONENT", "name": "Button", "absoluteBoundingBox": {"x": 500, "y": 100, "width": 120, "height": 40},
     "componentPropertyDefinitions": {
       "Label#3:0": {"type": "TEXT", "defaultValue": "Click"},
       "Show icon#3:1": {"type": "BOOLEAN", "defaultValue": true}},
     "children": [{"id": "2:2", "type": "TEXT", "name": "Label", "characters": "Click",
       "absoluteBoundingBox": {"x": 510, "y": 110, "width": 100, "height": 20},
       "componentPropertyReferences": {"characters": "Label#3:0"}, "style": {"fontFamily": "Inter", "fontSize": 14}}]},
    {"id": "4:1", "type": "INSTANCE", "name": "Button", "componentId": "2:1",
     "absoluteBoundingBox": {"x": 500, "y": 200, "width": 120, "height": 40},
     "componentProperties": {"Label#3:0": {"type": "TEXT", "value": "Buy"}, "Show icon#3:1": {"type": "BOOLEAN", "value": false}},
     "children": [{"id": "I4:1;2:2", "type": "TEXT", "name": "Label", "characters": "Buy",
       "absoluteBoundingBox": {"x": 510, "y": 210, "width": 100, "height": 20}}]}
   ]}
 ]},
 "components": {"2:1": {"key": "k", "name": "Button", "description": "Primary button"}},
 "styles": {"S:1": {"key": "s", "name": "Surface/White", "styleType": "FILL"}}
}`

func byFigmaID(doc *model.Document, id string) *model.Node {
	var hit *model.Node
	for _, p := range doc.Pages {
		model.WalkAll(p.Children, func(n *model.Node) bool {
			if n.Data["figmaId"] == id {
				hit = n
			}
			return true
		})
	}
	return hit
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func TestImportFile(t *testing.T) {
	res, err := Import([]byte(fileFixture))
	if err != nil {
		t.Fatal(err)
	}
	doc := res.Doc
	if doc.Name != "Test File" || len(doc.Pages) != 1 {
		t.Fatalf("doc = %q, %d pages", doc.Name, len(doc.Pages))
	}
	page := doc.Pages[0]
	frame := byFigmaID(doc, "1:1")
	if page.Name != "Page A" || !near(page.Background.R, 0.9) || len(page.Children) != 3 {
		t.Fatalf("page = %+v", page)
	}
	if len(page.FlowStarts) != 1 || page.FlowStarts[0].NodeID != frame.ID {
		t.Errorf("flow starts = %+v", page.FlowStarts)
	}
	if frame.X != 100 || frame.W != 300 || !frame.ClipContent || doc.Node(frame.ID) != frame {
		t.Errorf("frame = %+v", frame)
	}
	l := frame.Layout
	if l == nil || l.Mode != model.LayoutVertical || l.Gap != 8 || l.Padding.Left != 16 ||
		l.PrimaryAlign != model.AlignSpaceBetween || l.CounterAlign != model.AlignCenter {
		t.Errorf("layout = %+v", l)
	}
	if len(frame.Effects) != 1 || frame.Effects[0].OffsetY != 2 || frame.Effects[0].Type != model.EffectDropShadow {
		t.Errorf("effects = %+v", frame.Effects)
	}
	if s := doc.Style(frame.FillStyleID); s == nil || s.Name != "Surface/White" || len(s.Paints) != 1 {
		t.Errorf("fill style = %+v", s)
	}

	title := byFigmaID(doc, "1:2")
	if title.X != 16 || title.Y != 12 || title.Text == nil || title.Text.Characters != "Hello" {
		t.Fatalf("title = %+v", title)
	}
	ts := title.Text.Style
	if ts.FontWeight != 700 || ts.FontSize != 20 || ts.LineHeight != 24 || !ts.Italic || ts.Align != model.TextCenter ||
		ts.Case != model.CaseUpper || ts.Decoration != model.DecorationUnderline || title.Text.AutoResize != model.TextAutoWidth {
		t.Errorf("text style = %+v", ts)
	}
	if title.LayoutChild.SizingH != model.SizingFill || title.LayoutChild.SizingV != model.SizingHug {
		t.Errorf("layout child = %+v", title.LayoutChild)
	}

	rect := byFigmaID(doc, "1:3")
	if !near(rect.Rotation, 30) || rect.W != 100 || rect.H != 50 || !near(rect.X, 0.8012701892) || !near(rect.Y, 51.6506350946) {
		t.Errorf("rotated rect = %v,%v %vx%v rot %v", rect.X, rect.Y, rect.W, rect.H, rect.Rotation)
	}
	// The model's transform must put the top-left corner back where Figma has it.
	if tl := frame.LocalTransform().Mul(rect.LocalTransform()).Apply(geom.Vec{}); !near(tl.X, 120) || !near(tl.Y, 130) {
		t.Errorf("rect top-left = %+v", tl)
	}
	if !rect.LayoutChild.Absolute || rect.Constraints.H != model.ConstraintCenter || rect.Constraints.V != model.ConstraintBoth {
		t.Errorf("rect constraints = %+v %+v", rect.LayoutChild, rect.Constraints)
	}
	if len(rect.Fills) != 2 || rect.Fills[0].Type != model.PaintLinear || rect.Fills[0].Angle != 90 || rect.Fills[1].Type != model.PaintSolid {
		t.Errorf("rect fills = %+v", rect.Fills)
	}
	if rect.Strokes[0].Opacity != 0.5 || rect.Stroke.Weight != 2 || rect.Stroke.Align != model.StrokeOutside || len(rect.Stroke.Dashes) != 2 {
		t.Errorf("rect stroke = %+v %+v", rect.Strokes, rect.Stroke)
	}
	if rect.CornerRadii == nil || rect.CornerRadii[0] != 4 || rect.CornerRadii[2] != 0 {
		t.Errorf("radii = %v", rect.CornerRadii)
	}

	comp := byFigmaID(doc, "2:1")
	label := byFigmaID(doc, "2:2")
	inst := byFigmaID(doc, "4:1")
	if comp.Type != model.TypeComponent || comp.Description != "Primary button" || len(comp.ComponentDefs) != 2 {
		t.Fatalf("component = %+v", comp)
	}
	if d := comp.ComponentDefs[1]; d.Name != "Show icon" || d.Type != model.PropBoolean || d.Default != "true" {
		t.Errorf("defs = %+v", comp.ComponentDefs)
	}
	if label.PropRefs["characters"] != "Label" || label.X != 10 {
		t.Errorf("label = %+v", label)
	}
	if inst.ComponentID != comp.ID || inst.PropValues["Label"] != "Buy" || inst.PropValues["Show icon"] != "false" {
		t.Errorf("instance = %+v", inst)
	}
	if kid := inst.Children[0]; kid.SourceID != label.ID {
		t.Errorf("instance child source = %q, want %q", kid.SourceID, label.ID)
	}
	if len(title.Interactions) != 1 || title.Interactions[0].DestinationID != comp.ID ||
		title.Interactions[0].Transition != model.TransitionDissolve || title.Interactions[0].DurationMs != 300 {
		t.Errorf("interactions = %+v", title.Interactions)
	}
	ids := map[string]bool{}
	model.WalkAll(page.Children, func(n *model.Node) bool {
		if n.ID == "" || ids[n.ID] {
			t.Errorf("bad or duplicate id %q", n.ID)
		}
		ids[n.ID] = true
		return true
	})
	all := strings.Join(res.Warnings, "\n")
	if !strings.Contains(all, "1 image paints") || !strings.Contains(all, "1 layers had variables bound") {
		t.Errorf("warnings = %v", res.Warnings)
	}
}

func TestImportNodes(t *testing.T) {
	src := `{"name": "F", "nodes": {"5:1": {"document": {"id": "5:1", "type": "VECTOR", "name": "Icon",
	  "absoluteBoundingBox": {"x": 40, "y": 50, "width": 10, "height": 10},
	  "fillGeometry": [{"path": "M0 0L10 0L10 10Z", "windingRule": "EVENODD"}],
	  "fills": [{"type": "SOLID", "color": {"r": 0, "g": 0, "b": 0, "a": 1}, "visible": false}]}}}}`
	res, err := Import([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	p := res.Doc.Pages[0]
	if len(p.Children) != 1 {
		t.Fatalf("children = %d", len(p.Children))
	}
	v := p.Children[0]
	if v.Type != model.TypeVector || v.X != 40 || !v.EvenOdd || v.PathData != "M0 0 L10 0 L10 10 Z" || !v.Fills[0].Hidden {
		t.Errorf("vector = %+v", v)
	}
}

func TestImportErrors(t *testing.T) {
	for _, src := range []string{`not json`, `{"foo": 1}`, `{"document": 5}`} {
		if _, err := Import([]byte(src)); err == nil {
			t.Errorf("Import(%s): want an error", src)
		}
	}
}
