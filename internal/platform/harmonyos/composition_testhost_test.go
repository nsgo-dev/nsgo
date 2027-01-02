//go:build js && wasm && nsgotest

package harmonyos

import (
	"encoding/json"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

type compositionBridgePlatform struct {
	core.ApproxTextEngine
	s *surface
}

func (p *compositionBridgePlatform) Mount(b *driver.MountBatch) { p.s.Mount(b) }
func (p *compositionBridgePlatform) RequestFrame()              {}
func (p *compositionBridgePlatform) SubmitGPU(driver.GPUFrame)  {}
func (p *compositionBridgePlatform) MountsAtOnce()              {}

func startCompositionHarness(t *testing.T, app func(cx *core.Scope) core.Node) (*surface, *testSurface, func()) {
	t.Helper()
	s := &surface{}
	s.m = newMounter(s)
	bridge := js.Global().Get("Object").New()
	s.bridge = bridge
	submit := js.FuncOf(func(_ js.Value, args []js.Value) any {
		var ops [][]any
		if err := json.Unmarshal([]byte(args[0].String()), &ops); err != nil {
			t.Error(err)
			return nil
		}
		for _, op := range ops {
			if op[0] != "sel" {
				continue
			}
			id := int(op[1].(float64))
			start, end := int(op[2].(float64)), int(op[3].(float64))
			time.AfterFunc(2*time.Millisecond, func() {
				s.event([]js.Value{js.ValueOf("selection"), js.ValueOf(id), js.ValueOf(start), js.ValueOf(end), js.ValueOf("")})
			})
		}
		return nil
	})
	typeInput := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	bridge.Set("submit", submit)
	bridge.Set("typeInput", typeInput)

	p := &compositionBridgePlatform{s: s}
	s.engine = engine.Start(p, app, engine.Options{Size: driver.Size{Width: 320, Height: 240}})
	s.engine.Sync()
	host := &testSurface{s: s, epoch: time.Now()}
	return s, host, func() {
		s.engine.Close()
		submit.Release()
		typeInput.Release()
	}
}

func TestHostInputCommitCompositionAndSendDuringComposition(t *testing.T) {
	t.Run("InputCommitComposition", func(t *testing.T) {
		var ref core.Ref
		var val *core.Signal[string]
		var post func(func())
		var changes []string
		var comps []core.Composition
		s, host, cleanup := startCompositionHarness(t, func(cx *core.Scope) core.Node {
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

		if err := host.Press(driver.Point{X: 20, Y: 15}, 0, driver.Modifiers{}); err != nil {
			t.Fatal(err)
		}
		s.engine.Sync()
		if err := host.Type("a"); err != nil {
			t.Fatal(err)
		}
		s.engine.Sync()

		// Without a composition, CommitComposition does nothing.
		changes, comps = nil, nil
		post(ref.CommitComposition)
		s.engine.Sync()
		if got := val.GetUntracked(); got != "a" || len(changes) != 0 || len(comps) != 0 {
			t.Fatalf("with nothing composed: text %q, changes %q, compositions %+v", got, changes, comps)
		}

		// What was composed stays as the user's commit.
		if err := host.Compose("ni"); err != nil {
			t.Fatal(err)
		}
		s.engine.Sync()
		post(ref.CommitComposition)
		s.engine.Sync()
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
		if err := host.Compose("hao"); err != nil {
			t.Fatal(err)
		}
		s.engine.Sync()
		comps = nil
		post(func() {
			ref.CommitComposition()
			val.Set("")
		})
		s.engine.Sync()
		if len(comps) == 0 || comps[len(comps)-1].Composing {
			t.Fatalf("after discard: compositions %+v, want ended", comps)
		}
		if got := val.GetUntracked(); got != "" {
			t.Fatalf("after discard: value %q, want empty", got)
		}
		if err := host.Type("b"); err != nil {
			t.Fatal(err)
		}
		s.engine.Sync()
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
		s, host, cleanup := startCompositionHarness(t, func(cx *core.Scope) core.Node {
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

		if err := host.Press(driver.Point{X: 20, Y: 15}, 0, driver.Modifiers{}); err != nil {
			t.Fatal(err)
		}
		s.engine.Sync()
		if err := host.Type("a"); err != nil {
			t.Fatal(err)
		}
		s.engine.Sync()
		if err := host.Compose("好"); err != nil {
			t.Fatal(err)
		}
		s.engine.Sync()
		post(send)
		s.engine.Sync()
		if err := host.Type("b"); err != nil {
			t.Fatal(err)
		}
		s.engine.Sync()
		post(send)
		s.engine.Sync()
		if len(sent) != 2 || sent[0] != "a好" || sent[1] != "b" {
			t.Fatalf("sent %q, want [a好 b]", sent)
		}
	})
}
