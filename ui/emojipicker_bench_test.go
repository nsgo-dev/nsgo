package ui

import (
	"io"
	"log"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func benchEmojiTree(b *testing.B, app func(cx *core.Scope) core.Node) (*core.Tree, *core.Scope, driver.NodeID, []driver.NodeID) {
	b.Helper()
	root := core.NewRoot(core.RootOptions{
		Post:         func(func()) {},
		Clock:        core.NewManualClock(time.Unix(0, 0)),
		RequestFrame: func() {},
	})
	tree := core.NewTree(root, core.ApproxTextEngine{})
	tree.SetViewPacing(false)
	tree.Resize(core.Size{Width: 400, Height: 420}, core.Geometry{})
	tree.Mount(func(cx *core.Scope) core.Node {
		cx.SetTheme(core.DefaultTheme())
		return app(cx)
	})
	var scrollID driver.NodeID
	var cellIDs []driver.NodeID
	for range 8 {
		batch := tree.Commit()
		if batch == nil {
			break
		}
		for _, it := range batch.Items {
			if it.Kind == driver.ItemCreate && it.View == driver.KindScroll {
				scrollID = it.ID
			}
			if it.Kind == driver.ItemEvents && it.Events&(1<<driver.EventMouseMove) != 0 {
				cellIDs = append(cellIDs, it.ID)
			}
		}
		if !tree.Pacing() {
			break
		}
		root.RunFrame()
	}
	if scrollID == 0 {
		b.Fatal("scroll view not found")
	}
	return tree, root, scrollID, cellIDs
}

func BenchmarkEmojiPickerMount(b *testing.B) {
	oldOut := log.Writer()
	log.SetOutput(io.Discard)
	defer log.SetOutput(oldOut)

	// Warm up one-time catalog inflation outside the timed loop.
	_ = base.SearchEmojis("", "en")

	var items int
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		root := core.NewRoot(core.RootOptions{
			Post:         func(func()) {},
			Clock:        core.NewManualClock(time.Unix(0, 0)),
			RequestFrame: func() {},
		})
		tree := core.NewTree(root, core.ApproxTextEngine{})
		tree.SetViewPacing(false)
		tree.Resize(core.Size{Width: 400, Height: 420}, core.Geometry{})
		tree.Mount(func(cx *core.Scope) core.Node {
			cx.SetTheme(core.DefaultTheme())
			return EmojiPicker{
				Recent: func() []string { return []string{"🔥", "🚀"} },
			}
		})
		for range 8 {
			if batch := tree.Commit(); batch != nil {
				items += len(batch.Items)
			}
			if !tree.Pacing() {
				break
			}
			root.RunFrame()
		}
		root.Dispose()
	}
	b.ReportMetric(float64(items)/float64(b.N), "items/op")
}

func BenchmarkEmojiPickerScroll(b *testing.B) {
	oldOut := log.Writer()
	log.SetOutput(io.Discard)
	defer log.SetOutput(oldOut)

	tree, root, scrollID, _ := benchEmojiTree(b, func(cx *core.Scope) core.Node {
		return EmojiPicker{
			Recent: func() []string { return []string{"🔥", "🚀"} },
		}
	})
	defer root.Dispose()
	y := core.Points(0)
	var items, creates, deletes int
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		y += 36
		if y > 7000 {
			y = 0
		}
		tree.Dispatch(driver.Event{Kind: driver.EventScroll, ID: scrollID, Point: core.Point{Y: y}})
		if batch := tree.Commit(); batch != nil {
			items += len(batch.Items)
			for _, it := range batch.Items {
				switch it.Kind {
				case driver.ItemCreate:
					creates++
				case driver.ItemDelete:
					deletes++
				}
			}
		}
	}
	b.ReportMetric(float64(items)/float64(b.N), "items/op")
	b.ReportMetric(float64(creates)/float64(b.N), "creates/op")
	b.ReportMetric(float64(deletes)/float64(b.N), "deletes/op")
}

func BenchmarkEmojiPickerSearch(b *testing.B) {
	oldOut := log.Writer()
	log.SetOutput(io.Discard)
	defer log.SetOutput(oldOut)

	var ref base.EmojiPickerRef
	tree, root, _, _ := benchEmojiTree(b, func(cx *core.Scope) core.Node {
		return EmojiPicker{
			Ref:    &ref,
			Recent: func() []string { return []string{"🔥", "🚀"} },
		}
	})
	defer root.Dispose()
	queries := []string{"r", "ro", "roc", "rock", "rocke", "rocket", ""}
	var items, creates, deletes int
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		ref.SetQuery(queries[i%len(queries)])
		if batch := tree.Commit(); batch != nil {
			items += len(batch.Items)
			for _, it := range batch.Items {
				switch it.Kind {
				case driver.ItemCreate:
					creates++
				case driver.ItemDelete:
					deletes++
				}
			}
		}
	}
	b.ReportMetric(float64(items)/float64(b.N), "items/op")
	b.ReportMetric(float64(creates)/float64(b.N), "creates/op")
	b.ReportMetric(float64(deletes)/float64(b.N), "deletes/op")
}

func BenchmarkEmojiPickerSkinTone(b *testing.B) {
	oldOut := log.Writer()
	log.SetOutput(io.Discard)
	defer log.SetOutput(oldOut)

	var tone *core.Signal[base.EmojiSkinTone]
	tree, root, _, _ := benchEmojiTree(b, func(cx *core.Scope) core.Node {
		tone = core.NewSignal(cx, base.SkinToneDefault)
		return EmojiPicker{
			SkinTone: tone.Get,
			Recent:   func() []string { return []string{"🔥", "🚀"} },
		}
	})
	defer root.Dispose()
	tones := base.EmojiSkinTones()
	var items, creates int
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		tone.Set(tones[(i+1)%len(tones)])
		if batch := tree.Commit(); batch != nil {
			items += len(batch.Items)
			for _, it := range batch.Items {
				if it.Kind == driver.ItemCreate {
					creates++
				}
			}
		}
	}
	b.ReportMetric(float64(items)/float64(b.N), "items/op")
	b.ReportMetric(float64(creates)/float64(b.N), "creates/op")
}

func BenchmarkEmojiPickerHover(b *testing.B) {
	oldOut := log.Writer()
	log.SetOutput(io.Discard)
	defer log.SetOutput(oldOut)

	tree, root, _, cellIDs := benchEmojiTree(b, func(cx *core.Scope) core.Node {
		return EmojiPicker{
			Recent: func() []string { return []string{"🔥", "🚀"} },
		}
	})
	defer root.Dispose()
	if len(cellIDs) < 2 {
		b.Fatalf("expected emoji cells, got %d", len(cellIDs))
	}
	var items, creates int
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		id := cellIDs[i%len(cellIDs)]
		tree.Dispatch(driver.Event{
			Kind: driver.EventMouseMove,
			ID:   id,
			Page: core.Point{X: core.Points(i % 300), Y: core.Points((i / 300) % 300)},
		})
		if batch := tree.Commit(); batch != nil {
			items += len(batch.Items)
			for _, it := range batch.Items {
				if it.Kind == driver.ItemCreate {
					creates++
				}
			}
		}
	}
	b.ReportMetric(float64(items)/float64(b.N), "items/op")
	b.ReportMetric(float64(creates)/float64(b.N), "creates/op")
}
