package core

import (
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestBackProgressFollowsBothDirectionsAndPreservesEdge(t *testing.T) {
	var updates []BackProgress
	var backs int
	h := newPhone(t, phone, func(cx *Scope) Node {
		cx.OnBackPressWith(func() bool {
			backs++
			return true
		}, BackOptions{
			OnProgress: func(p BackProgress) {
				updates = append(updates, p)
			},
		})
		return View{Style: Style{FlexGrow: 1}}
	})
	h.commit()

	// Start from the right edge, move forward, move back, clamp out-of-range/NaN, then cancel.
	h.tree.Dispatch(driver.Event{
		Kind:  driver.EventBackStarted,
		Index: driver.BackEdgeRight,
		Phase: GestureBegan,
		Value: 0.05,
	})
	// Even if a subsequent move reports a different index, the original starting edge is preserved.
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeLeft, Phase: GestureChanged, Value: 0.4})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeRight, Phase: GestureChanged, Value: 0.75})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeRight, Phase: GestureChanged, Value: 0.25})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeRight, Phase: GestureChanged, Value: -0.3})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeRight, Phase: GestureChanged, Value: 1.4})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeRight, Phase: GestureChanged, Value: float32(math.NaN())})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackCancelled, Index: driver.BackEdgeRight, Phase: GestureCancelled})

	want := []BackProgress{
		{Edge: BackEdgeRight, Progress: 0.05, Phase: BackGestureStart},
		{Edge: BackEdgeRight, Progress: 0.4, Phase: BackGestureMove},
		{Edge: BackEdgeRight, Progress: 0.75, Phase: BackGestureMove},
		{Edge: BackEdgeRight, Progress: 0.25, Phase: BackGestureMove},
		{Edge: BackEdgeRight, Progress: 0, Phase: BackGestureMove},
		{Edge: BackEdgeRight, Progress: 1, Phase: BackGestureMove},
		{Edge: BackEdgeRight, Progress: 0, Phase: BackGestureMove},
		{Edge: BackEdgeRight, Progress: 0, Phase: BackGestureCancel},
	}
	if !slices.Equal(updates, want) {
		t.Fatalf("updates = %+v\nwant    = %+v", updates, want)
	}
	if backs != 0 {
		t.Fatalf("backs after cancel = %d, want 0", backs)
	}
}

func TestBackProgressFinishDispatchesFinishThenSingleBack(t *testing.T) {
	var trace []string
	var finished BackProgress
	h := newPhone(t, phone, func(cx *Scope) Node {
		cx.OnBackPressWith(func() bool {
			trace = append(trace, "back")
			return true
		}, BackOptions{
			OnProgress: func(p BackProgress) {
				trace = append(trace, p.Phase.String())
				if p.Phase == BackGestureFinish {
					finished = p
				}
			},
		})
		return View{Style: Style{FlexGrow: 1}}
	})
	h.commit()

	h.tree.Dispatch(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeLeft, Phase: GestureBegan, Value: 0})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeLeft, Phase: GestureChanged, Value: 0.6})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack, Index: driver.BackEdgeLeft, Phase: GestureEnded, Value: 1})

	wantTrace := []string{"start", "move", "finish", "back"}
	if !slices.Equal(trace, wantTrace) {
		t.Fatalf("trace = %v, want %v", trace, wantTrace)
	}
	if finished != (BackProgress{Edge: BackEdgeLeft, Progress: 1, Phase: BackGestureFinish}) {
		t.Fatalf("finish event = %+v, want left/1/finish", finished)
	}

	// Plain back button (no predictive gesture) runs one-step back without OnProgress.
	trace = nil
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	if !slices.Equal(trace, []string{"back"}) {
		t.Fatalf("plain back trace = %v, want [back]", trace)
	}
}

func TestBackProgressOwnershipModalAndStackSuppression(t *testing.T) {
	var modalOpen, sheetOpen *Signal[bool]
	var pageUpdates, sheetUpdates []BackProgress
	var modalCloses, sheetBacks, pageBacks int

	h := newPhone(t, phone, func(cx *Scope) Node {
		modalOpen = NewSignal(cx, false)
		sheetOpen = NewSignal(cx, true)
		// Older page handler behind the sheet.
		cx.OnBackPressWith(func() bool {
			pageBacks++
			return true
		}, BackOptions{
			OnProgress: func(p BackProgress) { pageUpdates = append(pageUpdates, p) },
		})
		// Newer bottom sheet handler taking back while sheetOpen.
		cx.OnBackPressWith(func() bool {
			sheetBacks++
			sheetOpen.Set(false)
			return true
		}, BackOptions{
			Takes:      sheetOpen.Get,
			OnProgress: func(p BackProgress) { sheetUpdates = append(sheetUpdates, p) },
		})
		return View{Style: Style{FlexGrow: 1}, Children: []Node{
			Stack{Style: Style{FlexGrow: 1}, Children: []Node{
				Screen{TestID: "home"},
				Screen{TestID: "detail"},
			}},
			Show{When: modalOpen.Get, Then: func(*Scope) Node {
				return Modal{
					TestID: "modal",
					OnRequestClose: func(string) {
						modalCloses++
						modalOpen.Set(false)
					},
					Children: []Node{View{Style: Style{FlexGrow: 1}}},
				}
			}},
		}}
	})
	h.commit()

	backPreviewItem := func(b *driver.MountBatch) driver.MountItem {
		t.Helper()
		for _, it := range b.Items {
			if it.Kind == driver.ItemBackPreview {
				return it
			}
		}
		t.Fatal("no ItemBackPreview in commit")
		return driver.MountItem{}
	}

	// 1. Sheet owns the gesture: page handler gets nothing, and navigation stack does NOT animate a second preview.
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeLeft, Phase: GestureBegan, Value: 0.1})
	it := backPreviewItem(h.commit())
	if it.ID != 0 || it.Uncovered != 0 || it.Scrim != 0 {
		t.Fatalf("ItemBackPreview while custom progress handler owns gesture = %+v, want all zero", it)
	}
	if home := h.find("home"); home.style.Display != DisplayNone {
		t.Fatalf("underlying screen display = %v while custom progress handler owns gesture, want DisplayNone", home.style.Display)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeLeft, Phase: GestureChanged, Value: 0.5})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackCancelled, Index: driver.BackEdgeLeft, Phase: GestureCancelled})
	h.commit()

	if len(pageUpdates) != 0 {
		t.Fatalf("page handler received updates while sheet owned gesture: %+v", pageUpdates)
	}
	if len(sheetUpdates) != 3 || sheetUpdates[0].Phase != BackGestureStart || sheetUpdates[1].Phase != BackGestureMove || sheetUpdates[2].Phase != BackGestureCancel {
		t.Fatalf("sheetUpdates = %+v, want start/move/cancel", sheetUpdates)
	}

	// 2. Modal taking back prevents updates from reaching either handler behind it.
	sheetUpdates = nil
	modalOpen.Set(true)
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeRight, Phase: GestureBegan, Value: 0.1})
	if it := backPreviewItem(h.commit()); it.ID != 0 || it.Uncovered != 0 {
		t.Fatalf("ItemBackPreview under modal = %+v, want zero", it)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeRight, Phase: GestureChanged, Value: 0.6})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack, Index: driver.BackEdgeRight, Phase: GestureEnded, Value: 1})
	h.commit()
	if len(sheetUpdates) != 0 || len(pageUpdates) != 0 {
		t.Fatalf("handlers behind modal received updates: sheet=%+v page=%+v", sheetUpdates, pageUpdates)
	}
	if modalCloses != 1 || sheetBacks != 0 || pageBacks != 0 {
		t.Fatalf("counts under modal: modalCloses=%d sheetBacks=%d pageBacks=%d, want 1/0/0", modalCloses, sheetBacks, pageBacks)
	}

	// 3. Modal opening mid-gesture cancels the page's sheet handler and routes finish to the modal.
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeLeft, Phase: GestureBegan, Value: 0.1})
	h.commit()
	modalOpen.Set(true)
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeLeft, Phase: GestureChanged, Value: 0.5})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack, Index: driver.BackEdgeLeft, Phase: GestureEnded, Value: 1})
	h.commit()
	if len(sheetUpdates) != 2 || sheetUpdates[0].Phase != BackGestureStart || sheetUpdates[1].Phase != BackGestureCancel {
		t.Fatalf("sheetUpdates when modal opened mid-gesture = %+v, want [start, cancel]", sheetUpdates)
	}
	if modalCloses != 2 || sheetBacks != 0 {
		t.Fatalf("counts after mid-gesture modal: modalCloses=%d sheetBacks=%d, want 2/0", modalCloses, sheetBacks)
	}
}

func TestBackProgressFallbackToExistingPreviewAndLegacyRuntime(t *testing.T) {
	var page, below, shade Ref
	var customActive *Signal[bool]
	var customUpdates []BackProgress
	var previewed, backs int

	h := newPhone(t, phone, func(cx *Scope) Node {
		customActive = NewSignal(cx, false)
		// Older handler uses existing BackOptions.Preview.
		cx.OnBackPressWith(func() bool { backs++; return true }, BackOptions{
			Preview:   func() (moving, uncovered, scrim *Ref) { return &page, &below, &shade },
			Previewed: func() { previewed++ },
		})
		// Newer custom progress handler only active while customActive is true.
		cx.OnBackPressWith(func() bool { backs++; return true }, BackOptions{
			Takes:      customActive.Get,
			OnProgress: func(p BackProgress) { customUpdates = append(customUpdates, p) },
		})
		return View{Style: Style{FlexGrow: 1}, Children: []Node{
			View{Ref: &below, TestID: "below", Style: Style{FlexGrow: 1}, Children: []Node{View{Ref: &shade, TestID: "shade"}}},
			View{Ref: &page, TestID: "page", Style: Style{FlexGrow: 1}},
		}}
	})
	h.commit()

	preview := func(ev driver.Event) driver.MountItem {
		t.Helper()
		h.tree.Dispatch(ev)
		for _, it := range h.commit().Items {
			if it.Kind == driver.ItemBackPreview {
				return it
			}
		}
		t.Fatal("no ItemBackPreview")
		return driver.MountItem{}
	}

	// 1. When no custom progress handler is active, existing BackOptions.Preview still works.
	it := preview(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeLeft, Phase: GestureBegan, Value: 0})
	if it.ID != h.find("page").id || it.Uncovered != h.find("below").id || it.Scrim != h.find("shade").id {
		t.Fatalf("fallback preview = %+v, want page/below/shade", it)
	}
	if len(customUpdates) != 0 {
		t.Fatalf("inactive custom handler received %+v", customUpdates)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack, ID: h.find("page").id})
	if previewed != 1 || backs != 0 {
		t.Fatalf("after Preview finish: previewed=%d backs=%d, want 1/0", previewed, backs)
	}

	// 2. Older Android / iOS EventBackStarted (Phase == 0) does not fire OnProgress and keeps one-step back.
	customActive.Set(true)
	h.commit()
	it = preview(driver.Event{Kind: driver.EventBackStarted})
	if it.ID != 0 || it.Uncovered != 0 {
		t.Fatalf("preview while customActive with Phase==0 = %+v, want zero", it)
	}
	if len(customUpdates) != 0 {
		t.Fatalf("legacy EventBackStarted (Phase==0) fired OnProgress: %+v", customUpdates)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	if backs != 1 {
		t.Fatalf("legacy one-step back count = %d, want 1", backs)
	}
}

func TestBackOptionsRejectsPreviewAndOnProgressTogether(t *testing.T) {
	var cx0 *Scope
	var a, b Ref
	h := newPhone(t, phone, func(cx *Scope) Node {
		cx0 = cx
		return View{}
	})
	h.commit()
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("OnBackPressWith with both Preview and OnProgress did not panic")
		}
	}()
	cx0.OnBackPressWith(func() bool { return true }, BackOptions{
		Preview:    func() (*Ref, *Ref, *Ref) { return &a, &b, nil },
		Previewed:  func() {},
		OnProgress: func(BackProgress) {},
	})
}
