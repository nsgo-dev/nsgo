package ui

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestTextSignal(t *testing.T) {
	root := core.NewRoot(core.RootOptions{Post: func(func()) {}})
	defer root.Dispose()
	n := core.NewSignal(root, 3)
	color := func() core.Color { return core.RGB(0x123456) }
	got := TextSignal(n, "Clicks: %d", 20, Semibold, color)
	want := Textf(func() string { return fmt.Sprintf("Clicks: %d", n.Get()) }, 20, Semibold, color)
	if got.Content != want.Content || !reflect.DeepEqual(got.Style, want.Style) || got.MaxLines != want.MaxLines {
		t.Fatalf("TextSignal = %+v, want %+v", got, want)
	}
	if got.ContentFunc == nil || want.ContentFunc == nil {
		t.Fatalf("TextSignal content func = %v, want non-nil", got.ContentFunc != nil)
	}
	if gc, wc := got.ContentFunc(), want.ContentFunc(); gc != wc {
		t.Fatalf("TextSignal content = %q, want %q", gc, wc)
	}
	if got.StyleFunc == nil || want.StyleFunc == nil {
		t.Fatalf("TextSignal style func = %v, want non-nil", got.StyleFunc != nil)
	}
	if !reflect.DeepEqual(got.StyleFunc(), want.StyleFunc()) {
		t.Fatalf("TextSignal style differs from Textf")
	}
}

func TestTextSignalFollowsSignal(t *testing.T) {
	headless(t)
	var count *core.Signal[int]
	app, _ := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		count = core.NewSignal(cx, 0)
		return TextSignal(count, "Clicks: %d", 20, Semibold, ColorsOf(cx).Text)
	})
	before := app.Find("text:Clicks: 0")
	app.Post(func() { count.Set(5) })
	app.Settle()
	after := app.Find("text:Clicks: 5")
	if after.ID != before.ID {
		t.Fatalf("TextSignal remounted when its signal changed: %v -> %v", before.ID, after.ID)
	}
	app.Post(func() { count.Set(12) })
	app.Settle()
	if got := app.Find("text:Clicks: 12"); got.ID != before.ID {
		t.Fatalf("TextSignal did not follow the signal to 12: id=%v, want %v", got.ID, before.ID)
	}
}
