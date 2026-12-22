package keys_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestSendDuringComposition(t *testing.T) {
	var ref core.Ref
	var composing, pending bool
	var sent []string
	var send func()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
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
			TestID: "field", Ref: &ref, Value: draft.Get, OnChange: draft.Set,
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
	app.Press("field")
	app.Type("field", "a")
	app.Compose("field", "好")
	app.Post(send)
	app.WaitUntil(5*time.Second, func() bool { return len(sent) > 0 && app.Find("field").Text == "" })
	app.Type("field", "b")
	app.Post(send)
	app.Settle()
	if len(sent) != 2 || sent[0] != "a好" || sent[1] != "b" {
		t.Fatalf("sent %q, want the committed draft followed by an ordinary send", sent)
	}
}

// TestInputCommitComposition ends an input method's composition from the app: what it composed stays, and a value the app set while it composed, such as a chat's cleared field, applies instead of waiting for an end the user never brings.
func TestInputCommitComposition(t *testing.T) {
	var ref core.Ref
	var val *core.Signal[string]
	var changes []string
	var comps []core.Composition
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		val = core.NewSignal(cx, "")
		return core.Input{
			TestID: "field",
			Ref:    &ref,
			Value:  val.Get,
			// A phone capitalizes the first letter of an empty field.
			AutoCapitalize: core.AutoCapitalizeNone,
			OnChange: func(s string) {
				changes = append(changes, s)
				val.Set(s)
			},
			OnCompositionChange: func(c core.Composition) { comps = append(comps, c) },
			Style:               core.Style{Width: core.Pt(240), Height: core.Pt(30)},
		}
	})
	app.Press("field")
	ended := func() bool { return len(comps) > 0 && !comps[len(comps)-1].Composing }

	// Without a composition it does nothing.
	app.Type("field", "a")
	changes, comps = nil, nil
	app.Post(ref.CommitComposition)
	app.Settle()
	if got := app.Find("field").Text; got != "a" || len(changes) != 0 || len(comps) != 0 {
		t.Fatalf("with nothing composed: text %q, changes %q, compositions %+v", got, changes, comps)
	}

	// What was composed stays as the user's commit.
	app.Compose("field", "ni")
	app.Post(ref.CommitComposition)
	app.WaitUntil(5*time.Second, ended)
	if got := app.Find("field").Text; got != "ani" {
		t.Fatalf("after the commit the field holds %q, want %q", got, "ani")
	}
	if len(changes) == 0 || changes[len(changes)-1] != "ani" {
		t.Fatalf("the commit reported changes %q, want the last to be %q", changes, "ani")
	}
	if v := app.Find("field"); v.Composing != "" {
		t.Fatalf("the field still composes %q", v.Composing)
	}

	// Discarding the draft replaces the composition with the empty value.
	app.Compose("field", "hao")
	comps = nil
	app.Post(func() {
		ref.CommitComposition()
		val.Set("")
	})
	app.WaitUntil(5*time.Second, ended)
	app.WaitUntil(5*time.Second, func() bool { return app.Find("field").Text == "" })
	app.Type("field", "b")
	if got := app.Find("field").Text; got != "b" {
		t.Fatalf("typing after the cleared composition left %q, want %q", got, "b")
	}
}
