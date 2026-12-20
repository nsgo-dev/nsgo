package engine

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Events a host sends while the app quits, from a quit handler or from
// another goroutine while one waits, go to the next app on the channel, in
// the order sent, and the quitting app hears none of them.
func TestHostEventsSentWhileTheAppQuitsReachTheNextApp(t *testing.T) {
	ch := core.NewHost()
	var mu sync.Mutex
	var first, next []any
	listen := func(heard *[]any) func(any) {
		return func(data any) {
			mu.Lock()
			*heard = append(*heard, data)
			mu.Unlock()
		}
	}

	p := &recorder{mounted: make(chan struct{}, 1)}
	e := Start(p, func(cx *core.Scope) core.Node {
		cx.OnHostEvent("n", listen(&first))
		cx.OnQuit(func(ctx context.Context) {
			ch.Send("n", 1)
			sent := make(chan struct{})
			go func() {
				ch.Send("n", 2)
				ch.Send("n", 3)
				close(sent)
			}()
			select {
			case <-sent:
			case <-ctx.Done():
			}
		})
		return core.View{}
	}, Options{Host: HostOptions{Channel: ch}})
	<-p.mounted
	ch.Send("n", 0)
	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(first) == 1
	})
	e.Close()

	p2 := &recorder{mounted: make(chan struct{}, 1)}
	e2 := Start(p2, func(cx *core.Scope) core.Node {
		cx.OnHostEvent("n", listen(&next))
		return core.View{}
	}, Options{Host: HostOptions{Channel: ch}})
	defer e2.Close()
	<-p2.mounted
	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(next) >= 3
	})
	mu.Lock()
	defer mu.Unlock()
	if !slices.Equal(first, []any{float64(0)}) {
		t.Errorf("the quitting app heard %v, want only the event sent before it quit", first)
	}
	if !slices.Equal(next, []any{float64(1), float64(2), float64(3)}) {
		t.Errorf("the next app heard %v, want [1 2 3]", next)
	}
}

// waitFor waits up to five seconds for ok.
func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatal("timed out")
		}
		time.Sleep(time.Millisecond)
	}
}

// The host's appearance stands in for the system's, and one the app forces
// wins over it.
func TestHostAppearanceStandsInForTheSystems(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 1)}
	var mu sync.Mutex
	var dark []bool
	var scope *core.Scope
	e := Start(p, func(cx *core.Scope) core.Node {
		scope = cx
		cx.Effect(func() {
			d := cx.Env().Dark()
			mu.Lock()
			dark = append(dark, d)
			mu.Unlock()
		})
		return core.View{}
	}, Options{})
	defer e.Close()
	<-p.mounted
	last := func() bool {
		e.Sync()
		mu.Lock()
		defer mu.Unlock()
		return dark[len(dark)-1]
	}
	e.SetEnvironment(driver.Environment{Dark: false})
	if last() {
		t.Fatal("dark before the host set an appearance")
	}
	e.SetHostEnvironment(HostEnvironment{Appearance: driver.AppearanceDark})
	if !last() {
		t.Fatal("the host's dark appearance did not show")
	}
	scope.Post(func() { scope.SetAppearance(core.AppearanceLight) })
	if last() {
		t.Fatal("the host's appearance won over the app's")
	}
	scope.Post(func() { scope.SetAppearance(core.AppearanceSystem) })
	if !last() {
		t.Fatal("the host's appearance did not return once the app followed the system")
	}
	e.SetHostEnvironment(HostEnvironment{})
	if last() {
		t.Fatal("dark once the host followed the system again")
	}
}
