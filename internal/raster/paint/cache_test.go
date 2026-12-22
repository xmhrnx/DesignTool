package paint

import (
	"bytes"
	"image"
	"image/png"
	"strconv"
	"testing"
)

func cachePNG(t testing.TB, size int) []byte {
	t.Helper()
	var buf bytes.Buffer
	im := image.NewRGBA(image.Rect(0, 0, size, size))
	for i := 3; i < len(im.Pix); i += 4 {
		im.Pix[i] = 255
	}
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func BenchmarkDecodeTexture(b *testing.B) {
	data := cachePNG(b, 1024)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := DecodeTexture(data); err != nil {
			b.Fatal(err)
		}
	}
}

func TestImageCacheLoadsOnce(t *testing.T) {
	c := &ImageCache{}
	if _, err := c.Get("img", nil); err == nil {
		t.Fatal("expected decode error")
	}
	data := cachePNG(t, 512)
	const count = 20
	results := make(chan *Texture, count)
	for range count {
		go func() {
			tex, err := c.Get("img", data)
			if err != nil {
				t.Error(err)
			}
			results <- tex
		}()
	}
	first := <-results
	for range count - 1 {
		if <-results != first {
			t.Error("concurrent loads duplicated the texture")
		}
	}
}

func TestImageCacheEviction(t *testing.T) {
	c := &ImageCache{}
	data := cachePNG(t, 4)
	get := func(key string) *Texture {
		t.Helper()
		tex, err := c.Get(key, data)
		if err != nil {
			t.Fatal(err)
		}
		return tex
	}
	first := get("hot")
	for i := range maxCached * 3 {
		get(strconv.Itoa(i))
		if get("hot") != first {
			t.Fatal("lost recently used texture")
		}
	}
	if len(c.byID) != maxCached || c.byID["0"] != nil {
		t.Fatalf("unexpected cache contents with %d entries", len(c.byID))
	}
	if testing.Short() {
		return
	}
	data = cachePNG(t, 1024)
	for i := range 12 {
		get("large" + strconv.Itoa(i))
		if c.bytes > maxTextureBytes {
			t.Fatalf("cache retained %d bytes", c.bytes)
		}
	}
	if c.byID["large0"] != nil || c.byID["large11"] == nil {
		t.Fatal("incorrect eviction by byte size")
	}
}
