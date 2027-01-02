//go:build !js

package miniprogram

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

func TestInputCompositionHoldsValueAndSelectionAndCommits(t *testing.T) {
	h := &fakeHost{}
	m := newMounter(h)
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindInput},
		{Kind: driver.ItemInsert, ID: 4, Parent: 1},
		{Kind: driver.ItemInput, ID: 4, Payload: &driver.InputConfig{}},
		{Kind: driver.ItemEvents, ID: 4, Events: maskOf(driver.EventChangeText, driver.EventCompositionChange, driver.EventSelectionChange, driver.EventBlur)},
	}})
	h.events, h.batches = nil, nil

	// User types "a", then starts inline composing "ni".
	m.edited(4, "a")
	m.composed(4, true, "ni")
	m.edited(4, "ani")
	if len(h.events) != 3 ||
		h.events[0].Kind != driver.EventChangeText || h.events[0].Text != "a" ||
		h.events[1].Kind != driver.EventCompositionChange || h.events[1].Text != "ni" || h.events[1].Finished ||
		h.events[2].Kind != driver.EventChangeText || h.events[2].Text != "ani" {
		t.Fatalf("events after compose = %+v", h.events)
	}

	// App sets Value and Selection during composition: both are held.
	h.batches = nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemInputValue, ID: 4, Value: "held", Count: 2},
		{Kind: driver.ItemSelection, ID: 4, Selection: driver.TextRange{Start: 1, End: 4}, Count: 3},
	}})
	if ops := h.ops("iv"); len(ops) != 0 {
		t.Fatalf("Value applied during composition: %v", ops)
	}
	if ops := h.ops("sel"); len(ops) != 0 {
		t.Fatalf("Selection applied during composition: %v", ops)
	}

	// Cancelling the inline composition suppresses the uncomposed edit and applies held value and selection.
	h.events, h.batches = nil, nil
	m.edited(4, "a")
	m.composed(4, false, "")
	if len(h.events) != 1 || h.events[0].Kind != driver.EventCompositionChange || !h.events[0].Finished {
		t.Fatalf("events after cancel = %+v, want only finished composition", h.events)
	}
	if got := m.view(4).value; got != "held" {
		t.Fatalf("value after cancel = %q, want held", got)
	}
	if ops := h.ops("iv"); len(ops) != 1 || ops[0] != `[4,"held"]` {
		t.Fatalf("iv ops after cancel = %v, want [[4,\"held\"]]", ops)
	}
	if ops := h.ops("sel"); len(ops) != 1 || ops[0] != `[4,1,4]` {
		t.Fatalf("sel ops after cancel = %v, want [[4,1,4]]", ops)
	}

	// CommitComposition without a held value ends composition and keeps the composed text.
	h.events, h.batches = nil, nil
	m.composed(4, true, "!")
	m.edited(4, "held!")
	h.events, h.batches = nil, nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCommitComposition, ID: 4},
	}})
	if len(h.events) != 1 || h.events[0].Kind != driver.EventCompositionChange || !h.events[0].Finished {
		t.Fatalf("events after CommitComposition = %+v", h.events)
	}
	if got := m.view(4).value; got != "held!" {
		t.Fatalf("value after CommitComposition = %q, want held!", got)
	}
	if ops := h.ops("iv"); len(ops) != 1 || ops[0] != `[4,"held!"]` {
		t.Fatalf("iv ops after CommitComposition = %v, want [[4,\"held!\"]]", ops)
	}

	// CommitComposition with a held value replaces the composed text.
	m.composed(4, true, "hao")
	m.edited(4, "held!hao")
	h.events, h.batches = nil, nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemInputValue, ID: 4, Value: "", Count: m.fieldState(m.view(4)).Count},
		{Kind: driver.ItemCommitComposition, ID: 4},
	}})
	if len(h.events) != 1 || h.events[0].Kind != driver.EventCompositionChange || !h.events[0].Finished {
		t.Fatalf("events after CommitComposition with held value = %+v", h.events)
	}
	if got := m.view(4).value; got != "" {
		t.Fatalf("value after replaced composition = %q, want empty", got)
	}
	if ops := h.ops("iv"); len(ops) != 1 || ops[0] != `[4,""]` {
		t.Fatalf("iv ops after replaced composition = %v, want [[4,\"\"]]", ops)
	}

	// CommitComposition without an active composition does nothing.
	h.events, h.batches = nil, nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCommitComposition, ID: 4},
	}})
	if len(h.events) != 0 || len(h.batches) != 0 {
		t.Fatalf("idle CommitComposition produced events=%+v batches=%v", h.events, h.batches)
	}

	// Blurring while composing ends the composition before EventBlur.
	m.composed(4, true, "x")
	m.edited(4, "x")
	h.events = nil
	m.field(4, driver.EventBlur, "")
	if len(h.events) != 2 || h.events[0].Kind != driver.EventCompositionChange || !h.events[0].Finished || h.events[1].Kind != driver.EventBlur {
		t.Fatalf("blur events = %+v, want finished composition then blur", h.events)
	}
}

type engineTestHost struct {
	fakeHost
	eng *engine.Engine
}

func (h *engineTestHost) dispatch(ev driver.Event) {
	h.fakeHost.dispatch(ev)
	if h.eng != nil {
		h.eng.Dispatch(ev)
	}
}

type engineTestPlatform struct {
	core.ApproxTextEngine
	m *mounter
}

func (p *engineTestPlatform) Mount(b *driver.MountBatch) { p.m.mount(b) }
func (p *engineTestPlatform) RequestFrame()              {}
func (p *engineTestPlatform) SubmitGPU(driver.GPUFrame)  {}
func (p *engineTestPlatform) MountsAtOnce()              {}

func startLiveSurfaceApp(t *testing.T, app func(cx *core.Scope) core.Node) (*engine.Engine, *liveSurface, func()) {
	t.Helper()
	h := &engineTestHost{}
	m := newMounter(h)
	p := &engineTestPlatform{m: m}
	eng := engine.Start(p, app, engine.Options{Size: driver.Size{Width: 320, Height: 240}})
	h.eng = eng
	eng.Sync()
	s := &liveSurface{m: m, syncFn: eng.Sync}
	return eng, s, eng.Close
}

func TestLiveSurfaceInputCommitCompositionAndSendDuringComposition(t *testing.T) {
	t.Run("InputCommitComposition", func(t *testing.T) {
		var ref core.Ref
		var val *core.Signal[string]
		var post func(func())
		var changes []string
		var comps []core.Composition
		eng, s, cleanup := startLiveSurfaceApp(t, func(cx *core.Scope) core.Node {
			post = cx.Post
			val = core.NewSignal(cx, "")
			return core.Input{
				TestID:              "field",
				Ref:                 &ref,
				Value:               val.Get,
				AutoCapitalize:      core.AutoCapitalizeNone,
				OnChange:            func(str string) { changes = append(changes, str); val.Set(str) },
				OnCompositionChange: func(c core.Composition) { comps = append(comps, c) },
				Style:               core.Style{Width: core.Pt(240), Height: core.Pt(30)},
			}
		})
		defer cleanup()

		if err := s.Press(driver.Point{X: 20, Y: 15}, 0, driver.Modifiers{}); err != nil {
			t.Fatal(err)
		}
		eng.Sync()
		if err := s.Type("a"); err != nil {
			t.Fatal(err)
		}
		eng.Sync()

		// Without a composition it does nothing.
		changes, comps = nil, nil
		post(ref.CommitComposition)
		eng.Sync()
		if got := val.GetUntracked(); got != "a" || len(changes) != 0 || len(comps) != 0 {
			t.Fatalf("with nothing composed: text %q, changes %q, compositions %+v", got, changes, comps)
		}

		// What was composed stays as the user's commit.
		if err := s.Compose("ni"); err != nil {
			t.Fatal(err)
		}
		eng.Sync()
		post(ref.CommitComposition)
		eng.Sync()
		if got := val.GetUntracked(); got != "ani" {
			t.Fatalf("after commit: value %q, want %q", got, "ani")
		}
		if len(changes) == 0 || changes[len(changes)-1] != "ani" {
			t.Fatalf("after commit: changes %q, want last %q", changes, "ani")
		}
		if len(comps) == 0 || comps[len(comps)-1].Composing {
			t.Fatalf("after commit: compositions %+v, want ended", comps)
		}

		// Discarding the draft replaces the composition with the empty value.
		if err := s.Compose("hao"); err != nil {
			t.Fatal(err)
		}
		eng.Sync()
		comps = nil
		post(func() {
			ref.CommitComposition()
			val.Set("")
		})
		eng.Sync()
		if len(comps) == 0 || comps[len(comps)-1].Composing {
			t.Fatalf("after discard: compositions %+v, want ended", comps)
		}
		if got := val.GetUntracked(); got != "" {
			t.Fatalf("after discard: value %q, want empty", got)
		}
		if err := s.Type("b"); err != nil {
			t.Fatal(err)
		}
		eng.Sync()
		if got := val.GetUntracked(); got != "b" {
			t.Fatalf("typing after cleared composition left %q, want %q", got, "b")
		}
	})

	t.Run("SendDuringComposition", func(t *testing.T) {
		var ref core.Ref
		var post func(func())
		var composing, pending bool
		var sent []string
		var send func()
		eng, s, cleanup := startLiveSurfaceApp(t, func(cx *core.Scope) core.Node {
			post = cx.Post
			draft := core.NewSignal(cx, "")
			send = func() {
				if composing {
					pending = true
					ref.CommitComposition()
					return
				}
				sent = append(sent, draft.GetUntracked())
				draft.Set("")
			}
			return core.Input{
				TestID:         "field",
				Ref:            &ref,
				Value:          draft.Get,
				OnChange:       draft.Set,
				AutoCapitalize: core.AutoCapitalizeNone,
				Style:          core.Style{Width: core.Pt(240), Height: core.Pt(30)},
				OnCompositionChange: func(c core.Composition) {
					composing = c.Composing
					if !composing && pending {
						pending = false
						send()
					}
				},
			}
		})
		defer cleanup()

		if err := s.Press(driver.Point{X: 20, Y: 15}, 0, driver.Modifiers{}); err != nil {
			t.Fatal(err)
		}
		eng.Sync()
		if err := s.Type("a"); err != nil {
			t.Fatal(err)
		}
		eng.Sync()
		if err := s.Compose("好"); err != nil {
			t.Fatal(err)
		}
		eng.Sync()
		post(send)
		eng.Sync()
		if err := s.Type("b"); err != nil {
			t.Fatal(err)
		}
		eng.Sync()
		post(send)
		eng.Sync()
		if len(sent) != 2 || sent[0] != "a好" || sent[1] != "b" {
			t.Fatalf("sent %q, want [a好 b]", sent)
		}
	})
}
