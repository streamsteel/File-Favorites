package app

import (
	"bytes"
	"image"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/streamsteel/File-Favorites/internal/model"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func iconTester(t *testing.T, view func()) *ui.Tester {
	t.Helper()
	testConfig(t)
	tt := ui.NewTester(view, 160, 64)
	t.Cleanup(func() {
		if u, e, w := tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites(); len(u)+len(e)+len(w) != 0 {
			t.Errorf("untracked=%v static=%v owned writes=%v", u, e, w)
		}
		tt.Close()
	})
	tt.Frame()
	return tt
}

func waitIcons(t *testing.T, tt *ui.Tester, cache *iconCache) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for cache.busy {
		if time.Now().After(deadline) {
			t.Fatal("icon request did not finish")
		}
		runtime.Gosched()
		tt.Frame()
	}
}

func TestPanelIconsViewportAndCache(t *testing.T) {
	dir := t.TempDir()
	file := testFile(t, dir, "report.pdf")
	var calls atomic.Int32
	cache := iconCache{fileIcon: func(path string, size int) ([]byte, error) {
		calls.Add(1)
		// The apptest shell supplies a PNG from a temporary path.
		return mygo.Shell.FileIcon(path, size)
	}}
	open := ui.NewSignal(true)
	var scroll ui.Element
	tt := iconTester(t, func() {
		ui.Show(open, func() {
			ui.ScrollView().Ref(&scroll).Style(s.Height(64), s.Gap(64)).Children(func() {
				cache.cellIcon(model.Item{Path: file}, false)
				cache.cellIcon(model.Item{Path: dir, IsDir: true}, false)
			})
		})
	})
	tt.Advance(100 * time.Millisecond)
	if cache.busy || calls.Load() != 0 {
		t.Fatal("icon lookup during slide")
	}
	check := func(path string, pixels int, count int32) {
		t.Helper()
		tt.Advance(slideDuration + 60*time.Millisecond)
		waitIcons(t, tt, &cache)
		icon := cache.icons[iconKey{path, pixels}]
		if icon == nil || calls.Load() != count {
			t.Fatalf("calls=%d expected %d, cached=%v", calls.Load(), count, cache.order)
		}
		if w, h := icon.Size(); w != pixels || h != w {
			t.Fatalf("bitmap %d×%d, expected %d×%d", w, h, pixels, pixels)
		}
	}
	check(file, 32, 1)
	scroll.ScrollTo(0, 64)
	check(dir, 32, 2)
	open.Set(false)
	tt.Frame()
	open.Set(true)
	check(file, 32, 2)
	tt.SetScale(2)
	check(file, 64, 3)
}

func TestPanelIconsCancelOnClose(t *testing.T) {
	dir := t.TempDir()
	file := testFile(t, dir, "task.txt")
	open := ui.NewSignal(true)
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	var calls atomic.Int32
	cache := iconCache{fileIcon: func(path string, size int) ([]byte, error) {
		calls.Add(1)
		<-release
		return mygo.Shell.FileIcon(path, size)
	}}
	tt := iconTester(t, func() {
		ui.Show(open, func() {
			ui.Row().Children(func() {
				cache.cellIcon(model.Item{Path: dir, IsDir: true}, false)
				cache.cellIcon(model.Item{Path: file}, false)
			})
		})
	})
	tt.Advance(300 * time.Millisecond)
	if !cache.busy || len(cache.pending) != 1 {
		t.Fatal("expected one active and one queued icon")
	}
	open.Set(false)
	tt.Frame()
	unblock()
	waitIcons(t, tt, &cache)
	if calls.Load() != 1 || len(cache.pending) != 0 || len(cache.icons) != 0 {
		t.Fatal("an obsolete icon was requested or retained")
	}
}

func TestPanelIconFallbackAndLimit(t *testing.T) {
	var calls atomic.Int32
	cache := iconCache{fileIcon: func(path string, _ int) ([]byte, error) {
		calls.Add(1)
		if path == "bad.pdf" {
			return []byte("not PNG"), nil
		}
		return nil, os.ErrPermission
	}}
	tt := iconTester(t, func() {
		ui.Row().Children(func() {
			cache.cellIcon(model.Item{Path: "bad.pdf"}, false)
			cache.cellIcon(model.Item{Path: "denied", IsDir: true}, false)
			cache.cellIcon(model.Item{Path: "missing"}, true)
		})
	})
	before := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	waitIcons(t, tt, &cache)
	if calls.Load() != 2 || len(cache.icons) != 0 || !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("expected both failures and the missing file to retain their fallback icons")
	}
	bitmap := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	for n := 0; n <= iconLimit; n++ {
		cache.remember(iconKey{strconv.Itoa(n), 1}, bitmap)
	}
	if len(cache.icons) != iconLimit || cache.icons[iconKey{"0", 1}] != nil {
		t.Fatal("icon cache failed to evict its oldest entry")
	}
}
