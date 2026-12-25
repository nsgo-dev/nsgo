package macos

import (
	"slices"
	"testing"
)

func makeCycle(rings ...[]string) *keyLoop[string] {
	nextMap := map[string]string{}
	prevMap := map[string]string{}
	for _, ring := range rings {
		for i, cur := range ring {
			nxt := ring[(i+1)%len(ring)]
			nextMap[cur] = nxt
			prevMap[nxt] = cur
		}
	}
	return &keyLoop[string]{
		rawNext: func(at string, backward bool) (string, bool) {
			if backward {
				v, ok := prevMap[at]
				return v, ok
			}
			v, ok := nextMap[at]
			return v, ok
		},
	}
}

func walkCycle(k *keyLoop[string], start string, backward bool) []string {
	out := []string{start}
	cur := start
	for range 64 {
		nxt, ok := k.next(cur, backward)
		if !ok || nxt == start {
			break
		}
		out = append(out, nxt)
		cur = nxt
	}
	return out
}

func TestKeyLoopDisjointOverlayPanel(t *testing.T) {
	// Main window loop: root -> trigger -> after -> root
	// Panel loop: panelHost -> popover -> one -> two -> panelHost
	loop := makeCycle(
		[]string{"root", "trigger", "after"},
		[]string{"panelHost", "popover", "one", "two"},
	)
	loop.spliceDisjoint("trigger", "popover")

	wantForward := []string{"root", "trigger", "popover", "one", "two", "panelHost", "after"}
	if got := walkCycle(loop, "root", false); !slices.Equal(got, wantForward) {
		t.Fatalf("forward = %v, want %v", got, wantForward)
	}
	wantBackward := []string{"root", "after", "panelHost", "two", "one", "popover", "trigger"}
	if got := walkCycle(loop, "root", true); !slices.Equal(got, wantBackward) {
		t.Fatalf("backward = %v, want %v", got, wantBackward)
	}
}

func TestKeyLoopSameWindowOverlay(t *testing.T) {
	// In-window overlay sits at the end of root's loop initially.
	loop := makeCycle([]string{"root", "trigger", "after", "popover", "one", "two"})
	loop.spliceSameLoop("trigger", "popover", "two")

	wantForward := []string{"root", "trigger", "popover", "one", "two", "after"}
	if got := walkCycle(loop, "root", false); !slices.Equal(got, wantForward) {
		t.Fatalf("forward = %v, want %v", got, wantForward)
	}
	wantBackward := []string{"root", "after", "two", "one", "popover", "trigger"}
	if got := walkCycle(loop, "root", true); !slices.Equal(got, wantBackward) {
		t.Fatalf("backward = %v, want %v", got, wantBackward)
	}
}

func TestKeyLoopNestedAndSharedPredecessorOverlays(t *testing.T) {
	// Two overlay panels sharing the same predecessor (spliced in reverse order)
	// plus a nested popover panel triggered from inside the first popover.
	loop := makeCycle(
		[]string{"root", "trigger", "after"},
		[]string{"p1", "one", "innerTrigger"},
		[]string{"p2", "two"},
		[]string{"p3", "nested"},
	)
	loop.spliceDisjoint("innerTrigger", "p3")
	loop.spliceDisjoint("trigger", "p2")
	loop.spliceDisjoint("trigger", "p1")

	wantForward := []string{"root", "trigger", "p1", "one", "innerTrigger", "p3", "nested", "p2", "two", "after"}
	if got := walkCycle(loop, "root", false); !slices.Equal(got, wantForward) {
		t.Fatalf("forward = %v, want %v", got, wantForward)
	}
	wantBackward := []string{"root", "after", "two", "p2", "nested", "p3", "innerTrigger", "one", "p1", "trigger"}
	if got := walkCycle(loop, "root", true); !slices.Equal(got, wantBackward) {
		t.Fatalf("backward = %v, want %v", got, wantBackward)
	}
}
