package core_test

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// Evaluate's answers come back by script, through the page's channel,
// never to OnMessage; a page leaving ends those still waiting.
func TestEvaluateAnswersThroughThePagesChannel(t *testing.T) {
	ref := new(core.Ref)
	var messages, got []string
	var lastErr error
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.WebView{Ref: ref, TestID: "web", Source: core.WebSource{HTML: "<p>hi</p>"},
			OnMessage: func(m string) { messages = append(messages, m) },
			Style:     core.Style{Width: core.Pt(100), Height: core.Pt(100)}}
	})
	answer := func(json string, err error) {
		lastErr = err
		if err != nil {
			got = append(got, "error: "+err.Error())
			return
		}
		got = append(got, json)
	}
	ref.Evaluate("document.title", answer)
	ref.Evaluate("missing()", answer)
	app.Settle()
	app.AnswerScript("id:web", `"Hello"`, "")
	app.AnswerScript("id:web", "", "missing is not defined")
	app.PostMessage("id:web", "the page's own")
	want := []string{`"Hello"`, "error: missing is not defined"}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("answers %q, want %q", got, want)
	}
	if len(messages) != 1 || messages[0] != "the page's own" {
		t.Errorf("OnMessage heard %q", messages)
	}
	got = nil
	lastErr = nil
	ref.Evaluate("1", answer)
	app.Settle()
	app.Navigate("id:web", driver.WebNavigation{URL: "https://example.com/"})
	if len(got) != 1 || !errors.Is(lastErr, core.ErrWebPageLeft) {
		t.Errorf("a page leaving answered %q (err=%v), want ErrWebPageLeft", got, lastErr)
	}
}

func TestEvaluateUnsupportedWithoutWebView(t *testing.T) {
	ref := new(core.Ref)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.WebView{Ref: ref, TestID: "web", Source: core.WebHTML("<p>hi</p>", "")}
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTV, HasWebView: false}))
	var calls int
	var gotErr error
	app.Post(func() {
		ref.Evaluate("1 + 1", func(_ string, err error) {
			calls++
			gotErr = err
		})
	})
	app.Settle()
	if calls != 1 || !errors.Is(gotErr, errors.ErrUnsupported) {
		t.Fatalf("Evaluate without HasWebView: calls=%d err=%v, want 1 call with errors.ErrUnsupported", calls, gotErr)
	}
}

func TestEvaluateSettlesOnUnmount(t *testing.T) {
	ref := new(core.Ref)
	var shown *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		shown = core.NewSignal(cx, true)
		return core.Show{
			When: shown.Get,
			Then: func(*core.Scope) core.Node {
				return core.WebView{Ref: ref, TestID: "web", Source: core.WebHTML("<p>hi</p>", "")}
			},
		}
	})

	var calls int
	var gotErr error
	app.Post(func() {
		ref.Evaluate("new Promise(() => {})", func(_ string, err error) {
			calls++
			gotErr = err
		})
	})
	app.Settle()

	app.Post(func() { shown.Set(false) })
	app.Settle()

	if calls != 1 || !errors.Is(gotErr, core.ErrWebViewClosed) {
		t.Fatalf("Evaluate on unmount: calls=%d err=%v, want 1 call with ErrWebViewClosed", calls, gotErr)
	}

	// Calling Evaluate after unmount also settles immediately once with ErrWebViewClosed.
	calls = 0
	gotErr = nil
	app.Post(func() {
		ref.Evaluate("1", func(_ string, err error) {
			calls++
			gotErr = err
		})
	})
	app.Settle()
	if calls != 1 || !errors.Is(gotErr, core.ErrWebViewClosed) {
		t.Fatalf("Evaluate after unmount: calls=%d err=%v, want 1 call with ErrWebViewClosed", calls, gotErr)
	}
}

func TestEvaluateContextCancelAndDeadlineRace(t *testing.T) {
	ref := new(core.Ref)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.WebView{
			Ref:    ref,
			TestID: "web",
			Source: core.WebHTML("<p>hi</p>", ""),
			Style:  core.Style{Width: core.Pt(100), Height: core.Pt(100)},
		}
	})

	// Pre-cancelled context fails immediately once.
	preCtx, preCancel := context.WithCancel(context.Background())
	preCancel()
	var preCalls int
	var preErr error
	app.Post(func() {
		ref.EvaluateContext(preCtx, "1", func(_ string, err error) {
			preCalls++
			preErr = err
		})
	})
	app.Settle()
	if preCalls != 1 || !errors.Is(preErr, context.Canceled) {
		t.Fatalf("pre-cancelled EvaluateContext: calls=%d err=%v, want 1 call with context.Canceled", preCalls, preErr)
	}

	// Concurrent cancel vs page reply settles exactly once under -race.
	for range 20 {
		ctx, cancel := context.WithCancel(context.Background())
		var calls atomic.Int32
		done := make(chan struct{}, 1)
		app.Post(func() {
			ref.EvaluateContext(ctx, "slow()", func(_ string, _ error) {
				calls.Add(1)
				select {
				case done <- struct{}{}:
				default:
				}
			})
		})
		app.Settle()
		go cancel()
		app.AnswerScript("id:web", `"ok"`, "")
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("EvaluateContext did not settle")
		}
		app.Settle()
		if got := calls.Load(); got != 1 {
			t.Fatalf("EvaluateContext invoked done %d times, want exactly 1", got)
		}
	}
}

// TestWebProcessGoneReachesOnErrorAndEndsEvaluates ends the page's content process: OnError hears a *WebError wrapping ErrWebProcessGone, and a pending Evaluate ends with it rather than waiting out its timeout.
func TestWebProcessGoneReachesOnErrorAndEndsEvaluates(t *testing.T) {
	ref := new(core.Ref)
	var errs []error
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.WebView{Ref: ref, TestID: "web", Source: core.WebSrc("https://example.com/"),
			OnError: func(err error) { errs = append(errs, err) },
			Style:   core.Style{Width: core.Pt(100), Height: core.Pt(100)}}
	})
	var evalErr error
	ref.Evaluate("1", func(_ string, err error) { evalErr = err })
	app.Settle()
	app.EndWebProcess("id:web")
	var we *core.WebError
	if len(errs) != 1 || !errors.As(errs[0], &we) || !errors.Is(we, core.ErrWebProcessGone) || we.URL != "https://example.com/" {
		t.Fatalf("OnError heard %v, want one *WebError wrapping ErrWebProcessGone", errs)
	}
	if !errors.Is(evalErr, core.ErrWebProcessGone) {
		t.Fatalf("pending Evaluate ended with %v, want ErrWebProcessGone", evalErr)
	}
}

// TestWebProcessGoneEndsEvaluatesWithoutOnError ends a pending Evaluate of a view without OnError when its content process ends.
func TestWebProcessGoneEndsEvaluatesWithoutOnError(t *testing.T) {
	ref := new(core.Ref)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.WebView{Ref: ref, TestID: "web", Source: core.WebSrc("https://example.com/"),
			Style: core.Style{Width: core.Pt(100), Height: core.Pt(100)}}
	})
	var evalErr error
	ref.Evaluate("1", func(_ string, err error) { evalErr = err })
	app.Settle()
	app.EndWebProcess("id:web")
	if !errors.Is(evalErr, core.ErrWebProcessGone) {
		t.Fatalf("pending Evaluate ended with %v, want ErrWebProcessGone", evalErr)
	}
}

// TestWebProcessGoneDistinguishedFromRefusalCancellationAndTeardown verifies
// that simulated renderer loss after load reports one ErrWebProcessGone error,
// while refused navigation, normal cancellation, and view unmount/teardown do not.
func TestWebProcessGoneDistinguishedFromRefusalCancellationAndTeardown(t *testing.T) {
	ref := new(core.Ref)
	var shown *core.Signal[bool]
	var errs []error
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		shown = core.NewSignal(cx, true)
		return core.Show{
			When: shown.Get,
			Then: func(sc *core.Scope) core.Node {
				sc.ProvideAccess(webCapsAccess{hosts: []string{"allowed.example"}})
				return core.WebView{
					Ref:       ref,
					TestID:    "web",
					Source:    core.WebSrc("https://allowed.example/doc"),
					DataStore: "docs-profile",
					OnError:   func(err error) { errs = append(errs, err) },
					Style:     core.Style{Width: core.Pt(120), Height: core.Pt(100)},
				}
			},
		}
	}, nsgotest.Environment(core.Environment{
		OS:                      core.OSMacOS,
		HasWebView:              true,
		HasIsolatedWebDataStore: true,
		WebViewCapabilities: core.WebViewCapabilities{
			IsolatedDataStore: true,
			FilterNavigation:  true,
		},
	}))

	// Initial load completes cleanly.
	app.Navigate("id:web", driver.WebNavigation{URL: "https://allowed.example/doc", Title: "Doc"})
	if len(errs) != 0 {
		t.Fatalf("unexpected initial errors: %v", errs)
	}

	// Refused navigation reports a *WebError that does NOT wrap ErrWebProcessGone.
	app.Post(func() { ref.Load(core.WebSrc("https://blocked.example/secret")) })
	app.Settle()
	if len(errs) != 1 {
		t.Fatalf("refused navigation produced %d errors (%v), want 1", len(errs), errs)
	}
	var we *core.WebError
	if !errors.As(errs[0], &we) || errors.Is(errs[0], core.ErrWebProcessGone) {
		t.Fatalf("refused navigation error = %#v, want *WebError not wrapping ErrWebProcessGone", errs[0])
	}
	errs = nil

	// Normal cancellation (StopLoading) and navigation do not report ErrWebProcessGone.
	app.Post(func() { ref.StopLoading() })
	app.Settle()
	app.Navigate("id:web", driver.WebNavigation{URL: "https://allowed.example/other"})
	if len(errs) != 0 {
		t.Fatalf("cancellation/navigation reported errors: %v", errs)
	}

	// Simulated renderer loss reports exactly one ErrWebProcessGone error.
	app.EndWebProcess("id:web")
	if len(errs) != 1 || !errors.As(errs[0], &we) || !errors.Is(errs[0], core.ErrWebProcessGone) {
		t.Fatalf("EndWebProcess reported %v, want one *WebError wrapping ErrWebProcessGone", errs)
	}
	errs = nil

	// Intentional unmount/teardown settles pending evaluations with ErrWebViewClosed
	// and never reports ErrWebProcessGone.
	var evalErr error
	app.Post(func() {
		ref.Evaluate("pending()", func(_ string, err error) { evalErr = err })
	})
	app.Settle()
	app.Post(func() { shown.Set(false) })
	app.Settle()
	if !errors.Is(evalErr, core.ErrWebViewClosed) {
		t.Fatalf("unmount eval error = %v, want ErrWebViewClosed", evalErr)
	}
	if len(errs) != 0 {
		t.Fatalf("intentional teardown reported OnError: %v", errs)
	}
}

// TestWebProcessGoneFailsPendingEvaluatesAndIgnoresLateReplies verifies that
// pending evaluations fail promptly in call order when the renderer terminates,
// late replies from the dead renderer are swallowed rather than re-invoking
// callbacks or leaking to OnMessage/OnMessageFrom, and new evaluations on the
// recovered page succeed.
func TestWebProcessGoneFailsPendingEvaluatesAndIgnoresLateReplies(t *testing.T) {
	ref := new(core.Ref)
	var messages []string
	var messagesFrom []core.WebMessage
	var errs []error
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.WebView{
			Ref:           ref,
			TestID:        "web",
			Source:        core.WebSrc("https://example.com/app"),
			OnError:       func(err error) { errs = append(errs, err) },
			OnMessage:     func(m string) { messages = append(messages, m) },
			OnMessageFrom: func(m core.WebMessage) { messagesFrom = append(messagesFrom, m) },
			Style:         core.Style{Width: core.Pt(120), Height: core.Pt(100)},
		}
	})
	app.Navigate("id:web", driver.WebNavigation{URL: "https://example.com/app"})

	var order []int
	var calls [2]int
	var evalErrs [2]error
	app.Post(func() {
		ref.Evaluate("first()", func(_ string, err error) {
			calls[0]++
			order = append(order, 1)
			evalErrs[0] = err
		})
		ref.Evaluate("second()", func(_ string, err error) {
			calls[1]++
			order = append(order, 2)
			evalErrs[1] = err
		})
	})
	app.Settle()

	app.EndWebProcess("id:web")
	if !slices.Equal(order, []int{1, 2}) || calls != [2]int{1, 1} {
		t.Fatalf("pending evaluations settled order=%v calls=%v, want [1 2] and [1 1]", order, calls)
	}
	for i, err := range evalErrs {
		if !errors.Is(err, core.ErrWebProcessGone) {
			t.Fatalf("eval[%d] err = %v, want ErrWebProcessGone", i, err)
		}
	}
	if len(errs) != 1 || !errors.Is(errs[0], core.ErrWebProcessGone) {
		t.Fatalf("OnError heard %v, want one ErrWebProcessGone", errs)
	}

	// Recover via Reload and start a fresh Evaluate on the recovered page.
	app.Post(func() { ref.Reload() })
	app.Settle()
	app.Navigate("id:web", driver.WebNavigation{URL: "https://example.com/app"})

	var freshResult string
	var freshErr error
	var freshCalls int
	app.Post(func() {
		ref.Evaluate("fresh()", func(res string, err error) {
			freshCalls++
			freshResult, freshErr = res, err
		})
	})
	app.Settle()

	// Deliver late replies for the two dead evaluations; both must be ignored.
	app.AnswerScript("id:web", `"stale-1"`, "")
	app.AnswerScript("id:web", `"stale-2"`, "")
	if calls != [2]int{1, 1} {
		t.Fatalf("late replies re-invoked terminated eval callbacks: calls=%v", calls)
	}
	if len(messages) != 0 || len(messagesFrom) != 0 {
		t.Fatalf("late replies leaked to message handlers: OnMessage=%v OnMessageFrom=%v", messages, messagesFrom)
	}
	if freshCalls != 0 {
		t.Fatalf("late replies prematurely settled fresh eval: calls=%d result=%q err=%v", freshCalls, freshResult, freshErr)
	}

	// Answer the recovered page's fresh evaluation and verify normal messaging.
	app.AnswerScript("id:web", `"recovered"`, "")
	if freshCalls != 1 || freshErr != nil || freshResult != `"recovered"` {
		t.Fatalf("fresh eval = calls:%d res:%q err:%v, want 1, \"recovered\", nil", freshCalls, freshResult, freshErr)
	}
	app.PostMessage("id:web", "live-message")
	if !slices.Equal(messages, []string{"live-message"}) {
		t.Fatalf("OnMessage after recovery = %v, want [live-message]", messages)
	}
}

// TestWebProcessGoneRecoveryViaReloadLoadAndSourceChange verifies that Reload,
// Load, and changing SourceFunc recover through the same Ref while preserving
// storage isolation and navigation policies.
func TestWebProcessGoneRecoveryViaReloadLoadAndSourceChange(t *testing.T) {
	ref := new(core.Ref)
	var source *core.Signal[core.WebSource]
	var errs []error
	subresources := &core.WebSubresources{Hosts: []string{"ok.example"}}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.ProvideAccess(webCapsAccess{hosts: []string{"ok.example"}})
		source = core.NewSignal(cx, core.WebSrc("https://ok.example/v1"))
		return core.WebView{
			Ref:          ref,
			TestID:       "web",
			SourceFunc:   source.Get,
			DataStore:    "workspace-a",
			Headers:      map[string]string{"X-App": "nsgo"},
			Subresources: subresources,
			OnError:      func(err error) { errs = append(errs, err) },
			Style:        core.Style{Width: core.Pt(120), Height: core.Pt(100)},
		}
	}, nsgotest.Environment(core.Environment{
		OS:                      core.OSMacOS,
		HasWebView:              true,
		HasIsolatedWebDataStore: true,
		WebViewCapabilities: core.WebViewCapabilities{
			IsolatedDataStore:    true,
			FilterNavigation:     true,
			RestrictSubresources: true,
		},
	}))

	initialID := app.FindMounted("id:web").ID
	checkPoliciesIntact := func(step string) {
		t.Helper()
		v := app.FindMounted("id:web")
		if v.ID != initialID {
			t.Fatalf("%s: view ID changed from %d to %d", step, initialID, v.ID)
		}
		if v.Web.DataStore != "workspace-a" {
			t.Fatalf("%s: DataStore = %q, want workspace-a", step, v.Web.DataStore)
		}
		if !v.Web.Restricted || v.Web.Navigable("https://evil.example/") || !v.Web.Navigable("https://ok.example/doc") {
			t.Fatalf("%s: navigation policy lost: restricted=%v hosts=%q", step, v.Web.Restricted, v.Web.Hosts)
		}
		if v.Web.Subresources == nil || !slices.Equal(v.Web.Subresources.Hosts, []string{"ok.example"}) {
			t.Fatalf("%s: Subresources lost: %+v", step, v.Web.Subresources)
		}
		if v.Web.Headers["X-App"] != "nsgo" {
			t.Fatalf("%s: Headers lost: %v", step, v.Web.Headers)
		}
	}

	app.Navigate("id:web", driver.WebNavigation{URL: "https://ok.example/v1"})

	// 1. Recover via Reload().
	app.EndWebProcess("id:web")
	if len(errs) != 1 || !errors.Is(errs[0], core.ErrWebProcessGone) {
		t.Fatalf("first EndWebProcess errs = %v", errs)
	}
	errs = nil
	app.Post(func() { ref.Reload() })
	app.Settle()
	cmds := app.FindMounted("id:web").WebCommands
	if len(cmds) == 0 || cmds[len(cmds)-1].Command != nsgotest.WebReload {
		t.Fatalf("expected WebReload command, got %+v", cmds)
	}
	app.Navigate("id:web", driver.WebNavigation{URL: "https://ok.example/v1"})
	checkPoliciesIntact("after Reload")

	// Disallowed Load after recovery is still refused without reporting ErrWebProcessGone.
	app.Post(func() { ref.Load(core.WebSrc("https://evil.example/")) })
	app.Settle()
	if len(errs) != 1 || errors.Is(errs[0], core.ErrWebProcessGone) {
		t.Fatalf("disallowed Load after Reload errs = %v, want non-process-gone refusal", errs)
	}
	errs = nil

	// 2. Recover via Load(newSource).
	app.EndWebProcess("id:web")
	if len(errs) != 1 || !errors.Is(errs[0], core.ErrWebProcessGone) {
		t.Fatalf("second EndWebProcess errs = %v", errs)
	}
	errs = nil
	loadedSrc := core.WebSrc("https://ok.example/loaded")
	app.Post(func() { ref.Load(loadedSrc) })
	app.Settle()
	cmds = app.FindMounted("id:web").WebCommands
	if last := cmds[len(cmds)-1]; last.Command != nsgotest.WebLoad || last.Data == nil || *last.Data.(*core.WebSource) != loadedSrc {
		t.Fatalf("expected WebLoad(%+v), got %+v", loadedSrc, last)
	}
	app.Navigate("id:web", driver.WebNavigation{URL: loadedSrc.Src})
	checkPoliciesIntact("after Load")

	// 3. Recover via changing SourceFunc.
	app.EndWebProcess("id:web")
	if len(errs) != 1 || !errors.Is(errs[0], core.ErrWebProcessGone) {
		t.Fatalf("third EndWebProcess errs = %v", errs)
	}
	errs = nil
	nextSrc := core.WebSrc("https://ok.example/v2")
	app.Post(func() { source.Set(nextSrc) })
	app.Settle()
	if got := app.FindMounted("id:web").Web.Source; got != nextSrc {
		t.Fatalf("Source after SourceFunc update = %+v, want %+v", got, nextSrc)
	}
	app.Navigate("id:web", driver.WebNavigation{URL: nextSrc.Src})
	checkPoliciesIntact("after SourceFunc change")

	// Evaluation succeeds through the same Ref after all three recovery paths.
	var res string
	var evalErr error
	app.Post(func() {
		ref.Evaluate("2 + 2", func(r string, err error) { res, evalErr = r, err })
	})
	app.Settle()
	app.AnswerScript("id:web", "4", "")
	if evalErr != nil || res != "4" {
		t.Fatalf("Evaluate after recovery = %q, %v; want 4, nil", res, evalErr)
	}
}
