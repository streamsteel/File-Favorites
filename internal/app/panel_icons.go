package app

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"slices"

	"github.com/streamsteel/File-Favorites/internal/model"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	cellIconSize = 32
	iconLimit    = 96
)

type iconKey struct {
	path   string
	pixels int
}

type iconRequest struct {
	key    iconKey
	target *ui.Signal[ui.ImageSource]
}

// A panel keeps one cache across opens. Only the UI thread touches it.
type iconCache struct {
	fileIcon func(string, int) ([]byte, error)
	icons    map[iconKey]*ui.Bitmap
	order    []iconKey
	pending  []*iconRequest
	busy     bool
}

func (cache *iconCache) cellIcon(it model.Item, missing bool) {
	art := document(it.Kind()).art
	if missing {
		art = gray.art
	} else if it.IsDir {
		art = folderArt
	}
	src := ui.NewSignal[ui.ImageSource](art)
	el := ui.Image(src).Style(s.Width(cellIconSize), s.Height(cellIconSize), s.NoShrink(true))
	if missing {
		return
	}
	host := ui.Current()
	scale := host.Scale()
	inView := el.InView(ui.InViewOptions{})
	ui.Watch(func() int {
		if !inView.Get() {
			return 0
		}
		return int(math.Ceil(cellIconSize * float64(scale.Get())))
	}, func(pixels, _ int) {
		if pixels == 0 {
			src.Set(art) // Scrolled-away cells must not pin evicted bitmaps.
			return
		}
		key := iconKey{it.Path, pixels}
		if hit := cache.icons[key]; hit != nil {
			src.Set(hit)
			return
		}
		req := &iconRequest{key: key, target: src}
		cancel := host.After(slideDuration, func() {
			cache.pending = append(cache.pending, req)
			cache.loadNext(host)
		})
		ui.OnCleanup(func() {
			cancel()
			req.target = nil
			if i := slices.Index(cache.pending, req); i >= 0 {
				cache.pending = slices.Delete(cache.pending, i, i+1)
			}
		})
	})
}

// Shell.FileIcon dispatches the system icon request back to the app thread.
// Run only one at a time, after the slide, and decode the returned PNG off
// the UI thread. The favorite itself is never opened as an image.
func (cache *iconCache) loadNext(host *ui.Context) {
	if cache.busy || len(cache.pending) == 0 {
		return
	}
	req := cache.pending[0]
	cache.pending = slices.Delete(cache.pending, 0, 1)
	cache.busy = true
	read := cache.fileIcon
	if read == nil {
		read = mygo.Shell.FileIcon
	}
	go func() {
		var img image.Image
		if data, err := read(req.key.path, req.key.pixels); err == nil {
			img, _ = png.Decode(bytes.NewReader(data))
		}
		host.Post(func() {
			cache.busy = false
			if req.target != nil && img != nil {
				bitmap := ui.NewBitmap(img)
				cache.remember(req.key, bitmap)
				req.target.Set(bitmap)
			}
			cache.loadNext(host)
		})
	}()
}

func (cache *iconCache) remember(key iconKey, bitmap *ui.Bitmap) {
	if cache.icons == nil {
		cache.icons = make(map[iconKey]*ui.Bitmap)
	}
	if len(cache.order) == iconLimit {
		delete(cache.icons, cache.order[0])
		cache.order = slices.Delete(cache.order, 0, 1)
	}
	cache.icons[key] = bitmap
	cache.order = append(cache.order, key)
}
