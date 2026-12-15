package ui

import (
	"fmt"
	"image"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

// imageCache decodes project images once and keeps their bitmaps.
type imageCache struct {
	root  string
	items map[string]*ui.Bitmap
	fail  map[string]error
}

func newImageCache(root string) *imageCache {
	return &imageCache{root: root, items: map[string]*ui.Bitmap{}, fail: map[string]error{}}
}

// get loads a project-relative image. Missing images return nil and an error
// that the inspector shows, rather than leaving a blank editor.
func (c *imageCache) get(rel string) (*ui.Bitmap, error) {
	if rel == "" {
		return nil, fmt.Errorf("no image path")
	}
	if b, ok := c.items[rel]; ok {
		return b, nil
	}
	if err, ok := c.fail[rel]; ok {
		return nil, err
	}
	abs := filepath.Join(c.root, filepath.FromSlash(rel))
	f, err := os.Open(abs)
	if err != nil {
		c.fail[rel] = err
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		c.fail[rel] = err
		return nil, err
	}
	b := ui.NewBitmap(img).Pixelated()
	c.items[rel] = b
	return b, nil
}

func (c *imageCache) clear() {
	c.items = map[string]*ui.Bitmap{}
	c.fail = map[string]error{}
}
