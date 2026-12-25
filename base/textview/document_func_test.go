package textview_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTextViewDocumentFuncMemoizesEqualDocuments(t *testing.T) {
	var tick *core.Signal[int]
	var label *core.Signal[string]
	customBuilds := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		tick = core.NewSignal(cx, 0)
		label = core.NewSignal(cx, "alpha")
		return textview.TextView{
			TestID: "tv",
			DocumentFunc: func() textview.Document {
				_ = tick.Get()
				return textview.Document{
					Blocks: []textview.Block{
						textview.Custom{Name: label.Get()},
					},
				}
			},
			RenderCustom: func(cx *core.Scope, c textview.Custom) core.Node {
				customBuilds++
				return core.Text{TestID: "custom", Content: c.Name}
			},
		}
	})
	app.Settle()
	if customBuilds != 1 || app.Find("id:custom").Text != "alpha" {
		t.Fatalf("initial: builds=%d text=%q", customBuilds, app.Find("id:custom").Text)
	}

	// Unrelated signal tick returns an equal Document: must not re-parse or rebuild blocks.
	app.Post(func() { tick.Set(1) })
	app.Settle()
	if customBuilds != 1 {
		t.Fatalf("equal Document rebuilt blocks: builds=%d, want 1", customBuilds)
	}

	// Changing content must update the rendered block.
	app.Post(func() { label.Set("beta") })
	app.Settle()
	if app.Find("id:custom").Text != "beta" {
		t.Fatalf("changed Document text=%q, want beta", app.Find("id:custom").Text)
	}
}
