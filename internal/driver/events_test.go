package driver

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"math/bits"
	"os"
	"testing"
)

func TestEventMaskDistinctPreviouslySharedKinds(t *testing.T) {
	allBits := EventMask(^uint64(0))
	if allBits.Has(0) {
		t.Fatal("EventMask.Has(0) = true, want false")
	}

	viewKinds := []EventKind{
		EventKeyDown,
		EventMouseDown,
		EventVideoPause,
		EventVideoPlay,
		EventFirstFrame,
		EventViewDrag,
		EventWebOpenWindow,
		EventWebFullScreen,
		EventBuffered,
		EventEnd,
		EventDragFilesEnd,
	}
	seenBits := map[EventMask]EventKind{}
	for _, k := range viewKinds {
		if k == 0 || k >= eventMaskEnd {
			t.Fatalf("%s (%d) is outside EventMask range 1..%d", k, k, eventMaskEnd-1)
		}
		bit := EventMask(1) << k
		if bits.OnesCount64(uint64(bit)) != 1 {
			t.Fatalf("%s (%d) does not produce a single EventMask bit: %#x", k, k, uint64(bit))
		}
		if prev, dup := seenBits[bit]; dup {
			t.Fatalf("%s and %s share EventMask bit %#x", prev, k, uint64(bit))
		}
		seenBits[bit] = k
		if !bit.Has(k) {
			t.Fatalf("bit for %s does not match Has(%s)", k, k)
		}
	}

	answerOnly := []EventKind{
		EventKey,
		EventAlert,
		EventImageInfo,
		EventMenuClosed,
		EventOpenURL,
	}
	for _, k := range answerOnly {
		if k < 64 {
			t.Errorf("%s (%d) is numbered inside EventMask range (< 64)", k, k)
		}
		if allBits.Has(k) {
			t.Errorf("EventMask(^0).Has(%s) = true, want false", k)
		}
		for _, vk := range viewKinds {
			if k == vk {
				t.Errorf("%s and %s have the same EventKind value %d", k, vk, k)
			}
		}
	}
}

func TestEventKindBitsUnique(t *testing.T) {
	if _, err := os.Stat("events.go"); err != nil {
		t.Skip("reads driver source on the development machine")
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "events.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	conf := types.Config{
		IgnoreFuncBodies: true,
		Error:            func(error) {},
	}
	pkg, _ := conf.Check("github.com/nsgo-dev/nsgo/internal/driver", fset, []*ast.File{file}, nil)
	if pkg == nil {
		t.Fatal("type checker returned nil package for events.go")
	}

	if eventMaskEnd > 64 {
		t.Fatalf("eventMaskEnd = %d, exceeds 64-bit EventMask capacity", eventMaskEnd)
	}

	eventKindType := pkg.Scope().Lookup("EventKind").Type()
	byValue := map[EventKind]string{}
	byBit := map[EventMask]string{}
	allBits := EventMask(^uint64(0))
	var maskCount, nonMaskCount int

	for _, name := range pkg.Scope().Names() {
		if !ast.IsExported(name) {
			continue
		}
		c, ok := pkg.Scope().Lookup(name).(*types.Const)
		if !ok || !types.Identical(c.Type(), eventKindType) {
			continue
		}
		val, ok := constant.Int64Val(c.Val())
		if !ok || val <= 0 || val > 255 {
			t.Errorf("%s has invalid EventKind value %v", name, c.Val())
			continue
		}
		k := EventKind(val)
		if prev, dup := byValue[k]; dup {
			t.Errorf("EventKind %s and %s share value %d", prev, name, k)
		}
		byValue[k] = name

		if got := k.String(); got != name {
			t.Errorf("%s.String() = %q, want %q (update kindnames_gen.go)", name, got, name)
		}

		if k < 64 {
			maskCount++
			if k >= eventMaskEnd {
				t.Errorf("%s (%d) is < 64 but >= eventMaskEnd (%d)", name, k, eventMaskEnd)
			}
			bit := EventMask(1) << k
			if prev, dup := byBit[bit]; dup {
				t.Errorf("view-subscribable EventKind %s and %s share EventMask bit %#x", prev, name, uint64(bit))
			}
			byBit[bit] = name
			if !bit.Has(k) {
				t.Errorf("EventMask(1<<%s).Has(%s) = false", name, name)
			}
		} else {
			nonMaskCount++
			if allBits.Has(k) {
				t.Errorf("non-mask EventKind %s (%d) matched EventMask(^0).Has", name, k)
			}
		}
	}

	if maskCount == 0 || nonMaskCount == 0 {
		t.Fatalf("discovered maskCount=%d nonMaskCount=%d, expected both > 0", maskCount, nonMaskCount)
	}
	if int(eventMaskEnd)-1 != maskCount {
		t.Errorf("eventMaskEnd-1 = %d, found %d exported maskable EventKind constants", eventMaskEnd-1, maskCount)
	}
}

func TestEventBackProgressMergeable(t *testing.T) {
	if !(Event{Kind: EventBackProgress, Phase: GestureChanged}).Mergeable() {
		t.Error("EventBackProgress(GestureChanged).Mergeable() = false, want true")
	}
	for _, phase := range []GesturePhase{0, GestureBegan, GestureEnded, GestureCancelled} {
		if (Event{Kind: EventBackProgress, Phase: phase}).Mergeable() {
			t.Errorf("EventBackProgress(%v).Mergeable() = true, want false", phase)
		}
	}
	for _, kind := range []EventKind{EventBack, EventBackStarted, EventBackCancelled} {
		if (Event{Kind: kind, Phase: GestureChanged}).Mergeable() {
			t.Errorf("%s.Mergeable() = true, want false", kind)
		}
	}
}

func TestModifiersHoldsShortcut(t *testing.T) {
	for _, c := range []struct {
		m        Modifiers
		altGraph bool
		want     bool
	}{
		{Modifiers{}, false, false},
		{Modifiers{Shift: true}, false, false},
		{Modifiers{Control: true}, false, true},
		{Modifiers{Alt: true}, false, true},
		{Modifiers{Platform: true, Shift: true}, false, true},
		{Modifiers{Control: true, Alt: true}, true, false},
		{Modifiers{Control: true, Alt: true, AltGraph: true}, false, false},
		{Modifiers{AltGraph: true}, false, false},
	} {
		if got := c.m.HoldsShortcut(c.altGraph); got != c.want {
			t.Errorf("%+v.HoldsShortcut(%v) = %v, want %v", c.m, c.altGraph, got, c.want)
		}
	}
	if got := ShortcutNames("k", Modifiers{Control: true, AltGraph: true}, false); len(got) != 2 || got[0] != "mod+k" || got[1] != "ctrl+k" {
		t.Errorf("ShortcutNames with AltGraph = %v, want [mod+k ctrl+k]", got)
	}
}
