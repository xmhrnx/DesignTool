package paint

import (
	"container/list"
	"sync"
)

const (
	maxCached       = 64
	maxTextureBytes = 32 << 20
)

// ImageCache keeps decoded textures by content hash. Only one caller
// decodes each missing image, while unrelated images can load in parallel.
type ImageCache struct {
	mu     sync.Mutex
	byID   map[string]*cacheEntry
	recent list.List
	bytes  int
}

type cacheEntry struct {
	ref     string
	texture *Texture
	err     error
	ready   chan struct{}
	elem    *list.Element
}

// DefaultCache is the process-wide texture cache used by the renderer.
var DefaultCache = &ImageCache{}

// Get returns the texture for ref, decoding data on first use.
func (c *ImageCache) Get(ref string, data []byte) (*Texture, error) {
	c.mu.Lock()
	if e := c.byID[ref]; e != nil {
		if e.elem != nil {
			c.recent.MoveToFront(e.elem)
			c.mu.Unlock()
		} else {
			c.mu.Unlock()
			<-e.ready
		}
		return e.texture, e.err
	}
	if c.byID == nil {
		c.byID = make(map[string]*cacheEntry)
	}
	e := &cacheEntry{ref: ref, ready: make(chan struct{})}
	c.byID[ref] = e
	c.mu.Unlock()

	e.texture, e.err = DecodeTexture(data)
	c.mu.Lock()
	defer c.mu.Unlock()
	defer close(e.ready)
	if e.err != nil || len(e.texture.Img.Pix) > maxTextureBytes {
		delete(c.byID, ref)
		return e.texture, e.err
	}
	e.elem = c.recent.PushFront(e)
	c.bytes += len(e.texture.Img.Pix)
	for c.recent.Len() > maxCached || c.bytes > maxTextureBytes {
		old := c.recent.Remove(c.recent.Back()).(*cacheEntry)
		c.bytes -= len(old.texture.Img.Pix)
		delete(c.byID, old.ref)
	}
	return e.texture, nil
}
