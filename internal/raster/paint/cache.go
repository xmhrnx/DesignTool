package paint

import "sync"

// maxCached bounds the number of decoded images kept in memory.
const maxCached = 64

// ImageCache keeps decoded textures by image reference. Image references
// are content hashes, so one cache can serve every document. It is safe
// for concurrent use.
type ImageCache struct {
	mu   sync.Mutex
	byID map[string]*Texture
}

// DefaultCache is the process-wide texture cache used by the renderer.
var DefaultCache = &ImageCache{}

// Get returns the texture for ref, decoding data on first use.
func (c *ImageCache) Get(ref string, data []byte) (*Texture, error) {
	c.mu.Lock()
	t, ok := c.byID[ref]
	c.mu.Unlock()
	if ok {
		return t, nil
	}
	t, err := DecodeTexture(data)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.byID == nil || len(c.byID) >= maxCached {
		c.byID = make(map[string]*Texture)
	}
	c.byID[ref] = t
	return t, nil
}
