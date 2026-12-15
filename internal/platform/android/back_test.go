package android

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/ui"
)

// A toolbar arrow and a completed predictive gesture name the screen to pop.
// The Java runtime can predate the Go module when the app updates only the latter.
func TestAndroidBackAcrossRuntimes(t *testing.T) {
	for _, tc := range []struct {
		name                string
		handshake           bool
		afterFourth         []byte
		back, begin, cancel byte
	}{
		{"0.5", false, nil, 18, 58, 59},
		{"0.6", false, []byte{capWebSnapshot | capNowPlaying, 0, 0, 0, capScrollTarget}, 64, 65, 66},
		{"negotiated", true, nil, 64, 65, 66},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ids := runtimeEventIDs(tc.handshake, tc.afterFourth)
			root := core.NewRoot(core.RootOptions{})
			t.Cleanup(root.Dispose)
			tree := core.NewTree(root, core.ApproxTextEngine{})
			tree.SetEnvironment(core.Environment{OS: core.OSAndroid, HeaderHeight: 64, PixelRatio: 2})
			tree.Resize(core.Size{Width: 390, Height: 844}, core.Geometry{})
			var nav *base.Nav[string]
			tree.Mount(func(cx *core.Scope) core.Node {
				nav = base.NewNav(cx, "home", "detail")
				return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, _ func() int) base.NavPage {
					return ui.NavPage(cx, base.NavPage{Title: route}, ui.NavHeader{OnBack: func() { nav.Pop(1) }})
				})
			})
			top := func(title string) driver.NodeID {
				t.Helper()
				for _, it := range tree.Commit().Items {
					if it.Kind == driver.ItemScreen && it.Screen().Title == title && it.Screen().CanGoBack {
						return it.ID
					}
				}
				t.Fatalf("no back button for %s", title)
				return 0
			}
			send := func(code byte, id driver.NodeID) {
				raw := encodeTestEvent(0, code, id, "", 0, nil, "")
				_, ev, _, _ := readEvent(&reader{buf: raw}, ids)
				tree.Dispatch(ev)
			}
			detail := top("detail")
			nav.Push("more")
			more := top("more")
			nav.Push("detail")
			top("detail")
			send(tc.back, 0) // system back without a gesture
			if got := nav.Routes(); !slices.Equal(got, []string{"home", "detail", "more"}) {
				t.Fatalf("system back left %v", got)
			}
			tree.Commit()
			send(tc.back, more)
			if got := nav.Routes(); !slices.Equal(got, []string{"home", "detail"}) {
				t.Fatalf("toolbar back left %v", got)
			}
			tree.Commit()
			for _, finish := range []bool{false, true} {
				send(tc.begin, 0)
				if b := tree.Commit(); b == nil || !slices.ContainsFunc(b.Items, func(it driver.MountItem) bool {
					return it.Kind == driver.ItemBackPreview && it.ID == detail
				}) {
					t.Fatal("back gesture did not preview detail")
				}
				if finish {
					send(tc.back, detail)
				} else {
					send(tc.cancel, 0)
					if nav.Depth() != 1 {
						t.Fatal("cancelled gesture popped detail")
					}
				}
				tree.Commit()
			}
			if got := nav.Routes(); !slices.Equal(got, []string{"home"}) {
				t.Fatalf("completed gesture left %v", got)
			}
		})
	}
}

// The same wire byte can be a back event in one runtime and a modal,
// inset or loading event in another. Translate before interpreting the body.
func TestAndroidEventNumberCollisions(t *testing.T) {
	old := runtimeEventIDs(false, nil)
	current := runtimeEventIDs(false, []byte{0})
	for _, tc := range []struct {
		ids  *eventIDs
		code byte
		want driver.EventKind
	}{
		{current, 18, driver.EventError},
		{old, 15, driver.EventError},
		{old, 64, driver.EventModalDismissed},
		{old, 65, driver.EventScreenInsets},
		{old, 22, driver.EventKey},
	} {
		raw := encodeTestEvent(0, tc.code, 7, "", 0, nil, "")
		_, ev, _, _ := readEvent(&reader{buf: raw}, tc.ids)
		if ev.Kind != tc.want {
			t.Errorf("event %d decoded as %v, want %v", tc.code, ev.Kind, tc.want)
		}
	}
	const events driver.EventMask = 1<<driver.EventPress | 1<<driver.EventError | 1<<driver.EventKeyDown | 1<<driver.EventWheel
	if got := old.mask(events); got != 1<<1|1<<15|1<<22|1<<61 {
		t.Errorf("0.5 subscribed to the wrong events: %#x", got)
	}
	if got := current.mask(events); got != uint64(events) {
		t.Errorf("current runtime received 0.5 subscriptions: %#x", got)
	}
}
