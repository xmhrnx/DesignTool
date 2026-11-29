package common

import (
	"fmt"

	"designtool/internal/model"
)

// Resolver turns layers of one document into Styles.
type Resolver struct {
	doc *model.Document
}

// NewResolver returns a resolver for doc. The document's parent links
// must be up to date (model.Document.Reindex).
func NewResolver(doc *model.Document) *Resolver { return &Resolver{doc: doc} }

// Doc returns the document being resolved.
func (r *Resolver) Doc() *model.Document { return r.doc }

// Resolve computes n's style. root marks a top-level exported layer,
// which ignores its parent's layout and its own offset.
func (r *Resolver) Resolve(n *model.Node, root bool) (Style, error) {
	s := Style{
		Rotation:  n.Rotation,
		FlipX:     n.FlipX,
		FlipY:     n.FlipY,
		BlendMode: blendCSS(n.BlendMode),
		Clip:      n.ClipContent && n.Type.IsFrameLike(),
		Hidden:    n.Hidden,
		Container: len(n.Children) > 0,
		Modes:     r.modeNames(n),
	}
	steps := []func(*model.Node, bool, *Style) error{
		r.resolvePosition, r.resolveSize, r.resolveFlex, r.resolveOpacity,
		r.resolveVisible, r.resolveFills, r.resolveBorder, r.resolveRadius,
		r.resolveEffects, r.resolveText,
	}
	for _, step := range steps {
		if err := step(n, root, &s); err != nil {
			return s, fmt.Errorf("layer %q: %w", n.Name, err)
		}
	}
	return s, nil
}
