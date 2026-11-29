package tokens

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// group is a token group that keeps its members in insertion order.
type group struct {
	keys    []string
	members map[string]any // *group or token
}

func newGroup() *group { return &group{members: map[string]any{}} }

// add stores tok at path below g, creating groups on the way.
func (g *group) add(path []string, tok token) error {
	cur := g
	for i, seg := range path {
		last := i == len(path)-1
		existing, ok := cur.members[seg]
		switch {
		case last && ok:
			return fmt.Errorf("token %q is defined twice", joinPath(path))
		case last:
			cur.keys = append(cur.keys, seg)
			cur.members[seg] = tok
		case !ok:
			child := newGroup()
			cur.keys = append(cur.keys, seg)
			cur.members[seg] = child
			cur = child
		default:
			child, isGroup := existing.(*group)
			if !isGroup {
				return fmt.Errorf("token %q is both a token and a group", joinPath(path[:i+1]))
			}
			cur = child
		}
	}
	return nil
}

// MarshalJSON writes the members in insertion order.
func (g *group) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range g.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		key, err := json.Marshal(k)
		if err != nil {
			return nil, err
		}
		val, err := json.Marshal(g.members[k])
		if err != nil {
			return nil, fmt.Errorf("token %q: %w", k, err)
		}
		b.Write(key)
		b.WriteByte(':')
		b.Write(val)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}
