package diff

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestAnnotationsAndDecorationsSkipUnchangedWork(t *testing.T) {
	var tick *core.Signal[int]
	var ann *core.Signal[[]Annotation]
	var dec *core.Signal[[]Decoration]
	var ref Ref
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		tick = core.NewSignal(cx, 0)
		ann = core.NewSignalFunc(cx, []Annotation(nil), nil)
		dec = core.NewSignalFunc(cx, []Decoration(nil), nil)
		return DiffView{
			Ref:      &ref,
			OldValue: func() string { return "a\nb\nc\n" },
			NewValue: func() string { return "a\nB\nc\n" },
			Annotations: func() []Annotation {
				_ = tick.Get()
				return ann.Get()
			},
			RenderAnnotation: func(cx *core.Scope, a Annotation) core.Node {
				return core.Text{Content: a.ID}
			},
			Decorations: func() []Decoration {
				_ = tick.Get()
				return dec.Get()
			},
		}
	})
	app.Settle()

	v := ref.v
	if v == nil {
		t.Fatal("diff view ref was not populated")
	}
	var hlBefore, geoBefore int
	app.Post(func() {
		hlBefore = v.hlRev.Get()
		geoBefore = v.geoBumpCount
	})
	app.Settle()

	// Unchanged empty annotations/decorations must not relayout or bump hlRev.
	app.Post(func() { tick.Set(1) })
	app.Settle()
	app.Post(func() {
		if got := v.hlRev.Get(); got != hlBefore {
			t.Errorf("unchanged empty decorations bumped hlRev: %d -> %d", hlBefore, got)
		}
		if v.geoBumpCount != geoBefore {
			t.Errorf("unchanged empty annotations triggered relayout: geoBumpCount %d -> %d", geoBefore, v.geoBumpCount)
		}
	})
	app.Settle()

	// Changing annotations must relayout.
	app.Post(func() {
		ann.Set([]Annotation{{ID: "n1", Side: New, Line: 2}})
	})
	app.Settle()
	var geoWithAnn int
	app.Post(func() {
		geoWithAnn = v.geoBumpCount
		if geoWithAnn <= geoBefore {
			t.Errorf("adding annotation did not relayout: before=%d after=%d", geoBefore, geoWithAnn)
		}
	})
	app.Settle()

	// Returning an equal annotation slice must not relayout again.
	app.Post(func() { tick.Set(2) })
	app.Settle()
	app.Post(func() {
		if v.geoBumpCount != geoWithAnn {
			t.Errorf("unchanged non-empty annotations triggered relayout: %d -> %d", geoWithAnn, v.geoBumpCount)
		}
	})
	app.Settle()

	// Changing decorations must bump hlRev; returning equal slice must not.
	app.Post(func() {
		dec.Set([]Decoration{{Side: New, Range: Range{Start: Position{1, 0}, End: Position{1, 1}}, Style: core.Style{Color: core.RGB(0xff0000)}}})
	})
	app.Settle()
	var hlWithDec int
	app.Post(func() {
		hlWithDec = v.hlRev.Get()
		if hlWithDec == hlBefore {
			t.Errorf("adding decoration did not bump hlRev")
		}
	})
	app.Settle()

	app.Post(func() { tick.Set(3) })
	app.Settle()
	app.Post(func() {
		if got := v.hlRev.Get(); got != hlWithDec {
			t.Errorf("unchanged non-empty decorations bumped hlRev: %d -> %d", hlWithDec, got)
		}
	})
	app.Settle()
}
