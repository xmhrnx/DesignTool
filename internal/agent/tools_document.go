package agent

import (
	"designtool/internal/editor"
	"designtool/internal/model"
)

// documentInfo summarizes the open document.
type documentInfo struct {
	Name        string     `json:"name"`
	Path        string     `json:"path,omitempty"`
	CurrentPage string     `json:"currentPage"`
	Pages       []pageInfo `json:"pages"`
	Layers      int        `json:"layers"`
	Components  []compInfo `json:"components"`
	Collections int        `json:"variableCollections"`
	Variables   int        `json:"variables"`
	Styles      int        `json:"styles"`
	Selection   []string   `json:"selection"`
	Unsaved     bool       `json:"unsaved"`
}

type pageInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	TopLevel int    `json:"topLevelLayers"`
}

type compInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Page string `json:"page"`
}

func (t *tools) documentTools() {
	add(t, "document_info", "Summarizes the open design document: pages, layer count, components, variables, styles, selection. Start here.",
		func(e *editor.Editor, _ struct{}) (any, error) {
			d := e.Doc
			info := documentInfo{Name: d.Name, Path: e.Path, CurrentPage: e.PageID, Layers: d.NodeCount(),
				Collections: len(d.Collections), Variables: len(d.Variables), Styles: len(d.Styles),
				Selection: e.Selection(), Unsaved: e.Dirty}
			for _, p := range d.Pages {
				info.Pages = append(info.Pages, pageInfo{p.ID, p.Name, len(p.Children)})
			}
			for _, c := range d.Components() {
				info.Components = append(info.Components, compInfo{c.ID, c.Name, d.PageOf(c.ID).ID})
			}
			return info, nil
		})
	add(t, "spec_reference", "Explains the compact layer spec used by build, get_tree and update (types, sizes, colors, auto layout, text).",
		func(*editor.Editor, struct{}) (any, error) { return specReference, nil })
}

// specReference documents the spec form for agents.
const specReference = `Layer spec (JSON):
type: frame | group | section | rect | ellipse | line | polygon | star | vector | text | component | instance
name, x, y (relative to parent; ignored inside auto layout unless absolute:true), rotation (deg), opacity (0-1), hidden
width/height: number | "hug" | "fill"   (frames with layout default to hug)
fill: "#rrggbb[aa]" | {type:"linear"|"radial", angle:180, stops:["#..","#.."]} | list | "none"
stroke: "#color", strokeWidth, strokeAlign: inside|center|outside
radius: n | [tl,tr,br,bl]; shadow: "sm"|"md"|"lg"|"xl"|{x,y,blur,spread,color,inner}; blur: n; clip: bool
Auto layout (frames/components): layout:"row"|"column"|"grid" (grid takes columns, rows, rowGap), gap:n|"auto", padding:n|[v,h]|[t,r,b,l],
  justify (main axis): start|center|end|between, align (cross axis): start|center|end|stretch, wrap:bool
Children in auto layout: grow:true (fill main axis), width/height:"fill", absolute:true
Text: text, fontSize, fontWeight (100-900|"bold"|"semibold"|"medium"), font, italic, lineHeight (px, or multiplier <4), letterSpacing (px), textAlign, color
Shapes: points (polygon/star), inner (star inner radius 0-1), path (vector: SVG path data in the layer box)
Instances: component (ID or name), props {propName: value}
Constraints (non auto layout parents): constrainH: left|right|both|center|scale, constrainV: top|bottom|both|center|scale
Variables: bind {fill|stroke|cornerRadius|gap|padding|opacity|width|height|characters|visible|fontSize|strokeWeight: variableNameOrID}
children: [...]`

// pageOf returns the page with id, or the current page for "".
func pageOf(e *editor.Editor, id string) (*model.Page, error) {
	if id == "" {
		return e.Page(), nil
	}
	if p := e.Doc.Page(id); p != nil {
		return p, nil
	}
	for _, p := range e.Doc.Pages {
		if p.Name == id {
			return p, nil
		}
	}
	return nil, errNotFound("page", id)
}
