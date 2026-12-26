package ui

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func BenchmarkAdaptCompactAuto(b *testing.B) {
	const count = 120

	makeApp := func(cx *core.Scope) core.Node {
		SetAdapt(cx, Adapt{Compact: CompactAuto})
		children := make([]core.Node, count)
		for i := range count {
			children[i] = compactForms(cx, func(cx *core.Scope, compact bool) core.Node {
				if compact {
					return core.View{Style: core.Style{Height: core.Pt(44)}}
				}
				return core.View{Style: core.Style{Height: core.Pt(32)}}
			})
		}
		return core.View{Children: children}
	}

	b.Run("Mount120", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			root := core.NewRoot(core.RootOptions{
				Post:         func(func()) {},
				Clock:        core.NewManualClock(time.Unix(0, 0)),
				RequestFrame: func() {},
			})
			tree := core.NewTree(root, core.ApproxTextEngine{})
			tree.SetViewPacing(false)
			tree.Resize(core.Size{Width: 1000, Height: 760}, core.Geometry{})
			tree.Mount(makeApp)
			_ = tree.Commit()
			root.Dispose()
		}
	})

	b.Run("ResizeWithinWide120", func(b *testing.B) {
		root := core.NewRoot(core.RootOptions{
			Post:         func(func()) {},
			Clock:        core.NewManualClock(time.Unix(0, 0)),
			RequestFrame: func() {},
		})
		defer root.Dispose()
		tree := core.NewTree(root, core.ApproxTextEngine{})
		tree.SetViewPacing(false)
		tree.Resize(core.Size{Width: 1000, Height: 760}, core.Geometry{})
		tree.Mount(makeApp)
		_ = tree.Commit()

		widths := [2]core.Points{960, 1000}
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			tree.Resize(core.Size{Width: widths[i&1], Height: 760}, core.Geometry{})
		}
	})

	b.Run("ResizeAcrossCompactWidth120", func(b *testing.B) {
		root := core.NewRoot(core.RootOptions{
			Post:         func(func()) {},
			Clock:        core.NewManualClock(time.Unix(0, 0)),
			RequestFrame: func() {},
		})
		defer root.Dispose()
		tree := core.NewTree(root, core.ApproxTextEngine{})
		tree.SetViewPacing(false)
		tree.Resize(core.Size{Width: 1000, Height: 760}, core.Geometry{})
		tree.Mount(makeApp)
		_ = tree.Commit()

		widths := [2]core.Points{CompactWidth - 100, CompactWidth + 200}
		b.ReportAllocs()
		b.ResetTimer()
		for i := range b.N {
			tree.Resize(core.Size{Width: widths[i&1], Height: 760}, core.Geometry{})
		}
	})
}
