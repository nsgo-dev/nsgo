package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// backgroundReleases returns the IDs of the background time holds b releases.
func backgroundReleases(b *driver.MountBatch) []uint32 {
	var ids []uint32
	for _, it := range b.Items {
		if it.Kind == driver.ItemReleaseBackgroundTime {
			ids = append(ids, it.Count)
		}
	}
	return ids
}

func TestBackgroundTimeHoldEndsOnce(t *testing.T) {
	for _, first := range []string{"release", "expire", "dispose"} {
		t.Run(first, func(t *testing.T) {
			var cx *Scope
			h := newHost(t, Size{Width: 100, Height: 100}, func(c *Scope) Node { cx = c; return View{} })
			h.commit()
			child := cx.Child()
			expired := 0
			var under *Scope
			release := child.HoldBackgroundTime("sync", func() { expired++; under = h.root.current() })
			hold := command(h.commit(), driver.ItemHoldBackgroundTime)
			if hold == nil || hold.Count == 0 || hold.Value != "sync" {
				t.Fatalf("hold = %+v", hold)
			}
			steps := map[string]func(){
				"release": func() { release(); h.drain() },
				"expire": func() {
					h.tree.Dispatch(driver.Event{Kind: driver.EventBackgroundTimeExpired, Count: hold.Count})
				},
				"dispose": child.Dispose,
			}
			steps[first]()
			if ids := backgroundReleases(h.commit()); len(ids) != 1 || ids[0] != hold.Count {
				t.Fatalf("%s released %v, want hold %d once", first, ids, hold.Count)
			}
			want := 0
			if first == "expire" {
				want = 1
				if under != child {
					t.Error("expired did not run under the scope that took the hold")
				}
			}
			for _, name := range []string{"release", "expire", "release", "dispose", "expire"} {
				steps[name]()
			}
			if ids := backgroundReleases(h.commit()); len(ids) != 0 {
				t.Errorf("the hold was released again: %v", ids)
			}
			if expired != want {
				t.Errorf("expired ran %d times, want %d", expired, want)
			}
			if len(h.tree.backgroundTime) != 0 {
				t.Errorf("%d holds left behind", len(h.tree.backgroundTime))
			}
		})
	}
}

func TestBackgroundTimeExpiryWithoutAHandler(t *testing.T) {
	var cx *Scope
	h := newHost(t, Size{Width: 100, Height: 100}, func(c *Scope) Node { cx = c; return View{} })
	h.commit()
	cx.HoldBackgroundTime("sync", nil)
	hold := command(h.commit(), driver.ItemHoldBackgroundTime)
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackgroundTimeExpired, Count: hold.Count})
	if ids := backgroundReleases(h.commit()); len(ids) != 1 {
		t.Fatalf("released %v, want the hold", ids)
	}
}
