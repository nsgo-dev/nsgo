//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

func testPNGBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	return buf.Bytes()
}

// TestMountSkipsGoOnlyImageItems verifies that Go-handled image items
// (ItemImageInfo and ItemImageCacheLimit) are omitted from the mount batch
// written to Java while still running in Go, whereas Java-handled image pins
// (ItemKeepImage and ItemReleaseImage) remain on the wire.
func TestMountSkipsGoOnlyImageItems(t *testing.T) {
	pngData := testPNGBytes(t, 4, 3)

	t.Run("mixed batch wire encoding and cache limit", func(t *testing.T) {
		prevLimit := imageload.CacheLimit()
		t.Cleanup(func() { imageload.SetCacheLimit(prevLimit) })

		pipe, err := os.Create(filepath.Join(t.TempDir(), "batches"))
		if err != nil {
			t.Fatal(err)
		}
		defer pipe.Close()

		s := &surface{
			out:     pipe,
			started: make(chan struct{}),
			main:    treeView{defaultsSent: true, images: map[driver.NodeID]*imageView{}},
		}
		close(s.started)
		s.EnableImages()
		s.EnableImageSizes()

		const wantLimit int64 = 4096
		items := []driver.MountItem{
			{Kind: driver.ItemImageInfo, Count: 7, Payload: &driver.ImageConfig{Source: driver.ImageSource{Data: pngData}}},
			{Kind: driver.ItemImageCacheLimit, Bytes: wantLimit},
			{Kind: driver.ItemKeepImage, Value: "keep-key"},
			{Kind: driver.ItemReleaseImage, Value: "release-key"},
			{Kind: driver.ItemTitle, Value: "after-image-info"},
		}
		if err := s.mount(&s.main, &driver.MountBatch{Root: 1, Items: items}); err != nil {
			t.Fatalf("mount: %v", err)
		}
		if got := imageload.CacheLimit(); got != wantLimit {
			t.Fatalf("imageload.CacheLimit() = %d, want %d", got, wantLimit)
		}

		if _, err := pipe.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		wire := bufio.NewReader(pipe)
		kind, payload, err := readMessage(wire)
		if err != nil {
			t.Fatalf("readMessage: %v", err)
		}
		if kind != msgBatch {
			t.Fatalf("message kind = %d, want msgBatch (%d)", kind, msgBatch)
		}
		if extraKind, _, err := readMessage(wire); err != io.EOF {
			t.Fatalf("unexpected trailing message kind=%d err=%v, want EOF", extraKind, err)
		}

		r := reader{buf: payload}
		if surfID := r.u32(); surfID != 0 {
			t.Fatalf("surface ID = %d, want 0", surfID)
		}
		if root := r.u32(); root != 1 {
			t.Fatalf("root = %d, want 1", root)
		}
		if anim := r.byte(); anim != 0 {
			t.Fatalf("layout animation = %d, want 0", anim)
		}
		if first := r.byte(); first != 0 {
			t.Fatalf("first = %d, want 0", first)
		}
		if count := r.u32(); count != 3 {
			t.Fatalf("wire item count = %d, want 3", count)
		}

		wantItems := []struct {
			kind  driver.ItemKind
			value string
		}{
			{driver.ItemKeepImage, "keep-key"},
			{driver.ItemReleaseImage, "release-key"},
			{driver.ItemTitle, "after-image-info"},
		}
		for i, want := range wantItems {
			gotKind := driver.ItemKind(r.byte())
			gotID := r.u32()
			gotVal := r.str()
			if gotKind != want.kind || gotID != 0 || gotVal != want.value {
				t.Fatalf("wire item %d = (%v, id=%d, %q), want (%v, id=0, %q)", i, gotKind, gotID, gotVal, want.kind, want.value)
			}
		}
		if len(r.buf) != 0 {
			t.Fatalf("trailing batch bytes = %d, want 0", len(r.buf))
		}
	})

	t.Run("ImageSize invokes andImageSizes without writing ItemImageInfo", func(t *testing.T) {
		var mu sync.Mutex
		var batchPayloads [][]byte

		s := &surface{
			out: folderTestPipe{write: func(p []byte) (int, error) {
				if len(p) >= 5 && p[0] == msgBatch {
					cp := append([]byte(nil), p[5:]...)
					mu.Lock()
					batchPayloads = append(batchPayloads, cp)
					mu.Unlock()
				}
				return len(p), nil
			}},
			started:       make(chan struct{}),
			env:           driver.Environment{OS: driver.OSAndroid, PixelRatio: 2, TypeScale: 1},
			main:          treeView{images: map[driver.NodeID]*imageView{}},
			overlays:      map[uint32]*overlay{},
			pendingScenes: map[uint32]*overlay{},
			fence:         newSurfaceFence(),
		}

		var scope *core.Scope
		eng := engine.Start(s, func(cx *core.Scope) core.Node {
			scope = cx
			return core.View{}
		}, engine.Options{
			Size:        driver.Size{Width: 360, Height: 640},
			Environment: driver.Environment{OS: driver.OSAndroid, PixelRatio: 2, TypeScale: 1},
		})
		s.engine = eng
		close(s.started)
		t.Cleanup(eng.Close)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := eng.WaitApplied(ctx, 0); err != nil {
			t.Fatalf("initial WaitApplied: %v", err)
		}

		mu.Lock()
		beforeCount := len(batchPayloads)
		mu.Unlock()

		type result struct {
			size core.Size
			err  error
		}
		gotCh := make(chan result, 1)
		scope.Post(func() {
			scope.ImageSize(core.ImageSource{Data: pngData}, func(sz core.Size, err error) {
				gotCh <- result{size: sz, err: err}
			})
		})

		select {
		case res := <-gotCh:
			if res.err != nil {
				t.Fatalf("ImageSize error: %v", res.err)
			}
			wantSize := core.Size{Width: 4, Height: 3}
			if res.size != wantSize {
				t.Fatalf("ImageSize = %+v, want %+v", res.size, wantSize)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for ImageSize callback")
		}

		mu.Lock()
		newBatches := append([][]byte(nil), batchPayloads[beforeCount:]...)
		mu.Unlock()
		if len(newBatches) == 0 {
			t.Fatal("expected a mount batch for ImageSize commit")
		}
		for i, payload := range newBatches {
			r := reader{buf: payload}
			_ = r.u32() // surface ID
			_ = r.u32() // root
			_ = r.byte()
			first := r.byte() != 0
			if first {
				t.Fatalf("follow-up batch %d unexpectedly had first=true", i)
			}
			if count := r.u32(); count != 0 {
				t.Fatalf("follow-up batch %d wire item count = %d, want 0 (ItemImageInfo must be omitted)", i, count)
			}
		}
	})

	t.Run("pixel frame index stays aligned after omitting ItemImageInfo", func(t *testing.T) {
		pipe, err := os.Create(filepath.Join(t.TempDir(), "batches"))
		if err != nil {
			t.Fatal(err)
		}
		defer pipe.Close()

		s := &surface{
			out:     pipe,
			started: make(chan struct{}),
			main:    treeView{defaultsSent: true, images: map[driver.NodeID]*imageView{}},
		}
		close(s.started)
		s.EnableImages()
		s.EnableImageSizes()

		px := image.NewRGBA(image.Rect(0, 0, 2, 2))
		items := []driver.MountItem{
			{Kind: driver.ItemImageInfo, Count: 9, Payload: &driver.ImageConfig{Source: driver.ImageSource{Data: pngData}}},
			driver.NewImageItem(1, &driver.ImageConfig{Source: driver.ImageSource{Pixels: px, Version: 1}}),
		}
		if err := s.mount(&s.main, &driver.MountBatch{Root: 1, Items: items}); err != nil {
			t.Fatalf("mount: %v", err)
		}

		if _, err := pipe.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		wire := bufio.NewReader(pipe)
		var sawPixelFrame, sawBatch bool
		for {
			kind, payload, err := readMessage(wire)
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("readMessage: %v", err)
			}
			r := reader{buf: payload}
			switch kind {
			case msgPixelFrame:
				sawPixelFrame = true
				if itemIdx := r.u32(); itemIdx != 0 {
					t.Fatalf("pixel frame item index = %d, want 0", itemIdx)
				}
			case msgBatch:
				sawBatch = true
				_ = r.u32() // surface ID
				_ = r.u32() // root
				_ = r.byte()
				_ = r.byte()
				if count := r.u32(); count != 1 {
					t.Fatalf("wire item count = %d, want 1", count)
				}
				if gotKind := driver.ItemKind(r.byte()); gotKind != driver.ItemImage {
					t.Fatalf("wire item 0 kind = %v, want ItemImage", gotKind)
				}
			}
		}
		if !sawPixelFrame || !sawBatch {
			t.Fatalf("sawPixelFrame=%t sawBatch=%t, want both true", sawPixelFrame, sawBatch)
		}
	})
}
