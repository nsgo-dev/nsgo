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

func TestModalOnBackPressWithOwnsBackPreviewAndProgress(t *testing.T) {
	var modalOpen, innerTakes, cancelOverlayOpen, topmostCancelOpen *Signal[bool]
	var previewMode *Signal[bool]
	var rootBacks, modalBacks, modalPreviewed, modalCloses, cancelOverlayCloses, topmostOverlayCloses int
	var rootUpdates, modalUpdates []BackProgress
	var movingRef, uncoveredRef, scrimRef Ref

	h := newPhone(t, phone, func(cx *Scope) Node {
		modalOpen = NewSignal(cx, false)
		innerTakes = NewSignal(cx, true)
		cancelOverlayOpen = NewSignal(cx, false)
		topmostCancelOpen = NewSignal(cx, false)
		previewMode = NewSignal(cx, false)

		// Background handler behind the modal.
		cx.OnBackPressWith(func() bool {
			rootBacks++
			return true
		}, BackOptions{
			OnProgress: func(p BackProgress) { rootUpdates = append(rootUpdates, p) },
		})

		return View{Style: Style{FlexGrow: 1}, Children: []Node{
			Show{When: modalOpen.Get, Then: func(*Scope) Node {
				return Modal{
					TestID: "modal",
					OnRequestClose: func(string) {
						modalCloses++
						modalOpen.Set(false)
					},
					Children: []Node{
						Show{When: previewMode.Get,
							Then: func(cx *Scope) Node {
								cx.OnBackPressWith(func() bool {
									modalBacks++
									return true
								}, BackOptions{
									Takes:     innerTakes.Get,
									Preview:   func() (*Ref, *Ref, *Ref) { return &movingRef, &uncoveredRef, &scrimRef },
									Previewed: func() { modalPreviewed++ },
								})
								return View{Style: Style{FlexGrow: 1}, Children: []Node{
									View{Ref: &uncoveredRef, TestID: "modal-below", Style: Style{FlexGrow: 1}, Children: []Node{
										View{Ref: &scrimRef, TestID: "modal-scrim"},
									}},
									View{Ref: &movingRef, TestID: "modal-page", Style: Style{FlexGrow: 1}},
								}}
							},
							Else: func(cx *Scope) Node {
								cx.OnBackPressWith(func() bool {
									modalBacks++
									return true
								}, BackOptions{
									Takes:      innerTakes.Get,
									OnProgress: func(p BackProgress) { modalUpdates = append(modalUpdates, p) },
								})
								return Stack{Style: Style{FlexGrow: 1}, Children: []Node{
									Screen{TestID: "modal-home"},
									Screen{TestID: "modal-detail"},
								}}
							},
						},
						Show{When: cancelOverlayOpen.Get, Then: func(*Scope) Node {
							return Overlay{
								OnCancel: func() {
									cancelOverlayCloses++
									cancelOverlayOpen.Set(false)
								},
								Children: []Node{View{}},
							}
						}},
					},
				}
			}},
			Show{When: topmostCancelOpen.Get, Then: func(*Scope) Node {
				return Overlay{
					Topmost: true,
					OnCancel: func() {
						topmostOverlayCloses++
						topmostCancelOpen.Set(false)
					},
					Children: []Node{View{}},
				}
			}},
		}}
	})
	h.commit()

	previewItem := func(ev driver.Event) driver.MountItem {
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

	// 1. Open modal: handler inside modal owns predictive back and EventBack; handler behind modal stays silent.
	modalOpen.Set(true)
	h.commit()

	it := previewItem(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeLeft, Phase: GestureBegan, Value: 0.1})
	if it.ID != 0 || it.Uncovered != 0 || it.Scrim != 0 {
		t.Fatalf("ItemBackPreview for modal OnProgress handler = %+v, want zero", it)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeLeft, Phase: GestureChanged, Value: 0.6})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack, Index: driver.BackEdgeLeft, Phase: GestureEnded, Value: 1})
	h.commit()

	wantUpdates := []BackProgress{
		{Edge: BackEdgeLeft, Progress: 0.1, Phase: BackGestureStart},
		{Edge: BackEdgeLeft, Progress: 0.6, Phase: BackGestureMove},
		{Edge: BackEdgeLeft, Progress: 1, Phase: BackGestureFinish},
	}
	if !slices.Equal(modalUpdates, wantUpdates) {
		t.Fatalf("modalUpdates = %+v, want %+v", modalUpdates, wantUpdates)
	}
	if modalBacks != 1 || modalCloses != 0 || rootBacks != 0 || len(rootUpdates) != 0 {
		t.Fatalf("after modal predictive back: modalBacks=%d modalCloses=%d rootBacks=%d rootUpdates=%v, want 1/0/0/[]", modalBacks, modalCloses, rootBacks, rootUpdates)
	}
	if h.find("modal-detail").screen.popped {
		t.Fatal("modal inner stack popped while modal OnBackPressWith took back")
	}

	// 2. Cancel-listening overlay inside the modal (and Topmost cancel overlay on root) blocks modal OnBackPressWith.
	modalUpdates = nil
	cancelOverlayOpen.Set(true)
	h.commit()
	if h.tree.activeBackHandler() != nil {
		t.Fatal("activeBackHandler should be nil while cancel overlay inside modal is open")
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	h.commit()
	if cancelOverlayCloses != 1 || modalBacks != 1 {
		t.Fatalf("cancel overlay in modal: overlayCloses=%d modalBacks=%d, want 1/1", cancelOverlayCloses, modalBacks)
	}

	topmostCancelOpen.Set(true)
	h.commit()
	if h.tree.activeBackHandler() != nil {
		t.Fatal("activeBackHandler should be nil while root Topmost cancel overlay is open")
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	h.commit()
	if topmostOverlayCloses != 1 || modalBacks != 1 {
		t.Fatalf("Topmost cancel overlay: topmostCloses=%d modalBacks=%d, want 1/1", topmostOverlayCloses, modalBacks)
	}

	// 3. Preview/Previewed inside the topmost modal works and dispatches Previewed on gesture completion.
	previewMode.Set(true)
	h.commit()
	it = previewItem(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeRight, Phase: GestureBegan, Value: 0})
	if it.ID != h.find("modal-page").id || it.Uncovered != h.find("modal-below").id || it.Scrim != h.find("modal-scrim").id {
		t.Fatalf("modal Preview item = %+v, want modal-page/modal-below/modal-scrim", it)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack, ID: h.find("modal-page").id})
	h.commit()
	if modalPreviewed != 1 || modalBacks != 1 || modalCloses != 0 || rootBacks != 0 {
		t.Fatalf("after modal Preview finish: previewed=%d modalBacks=%d modalCloses=%d rootBacks=%d, want 1/1/0/0", modalPreviewed, modalBacks, modalCloses, rootBacks)
	}

	// 4. When modal handler's Takes is false, back pops the modal's inner stack, then closes the modal, then reaches root handler.
	previewMode.Set(false)
	innerTakes.Set(false)
	h.commit()
	if h.tree.activeBackHandler() != nil {
		t.Fatal("activeBackHandler should be nil when modal handler Takes=false and modal covers root handler")
	}
	// First back pops modal-detail.
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	h.commit()
	if !h.find("modal-detail").screen.popped || modalCloses != 0 || rootBacks != 0 {
		t.Fatalf("after popping modal stack: popped=%v modalCloses=%d rootBacks=%d, want true/0/0", h.find("modal-detail").screen.popped, modalCloses, rootBacks)
	}
	// Second back closes the modal via OnRequestClose.
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	h.commit()
	if modalCloses != 1 || rootBacks != 0 {
		t.Fatalf("after closing modal: modalCloses=%d rootBacks=%d, want 1/0", modalCloses, rootBacks)
	}
	// Third back now reaches the root handler behind the closed modal.
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	h.commit()
	if rootBacks != 1 {
		t.Fatalf("after modal closed, rootBacks = %d, want 1", rootBacks)
	}
}

func TestStackedModalsIsolateLowerModalOnBackPressWith(t *testing.T) {
	var lowerOpen, upperOpen, upperHandlerTakes *Signal[bool]
	var rootBacks, lowerBacks, upperBacks, lowerCloses, upperCloses int
	var lowerUpdates, upperUpdates []BackProgress

	h := newPhone(t, phone, func(cx *Scope) Node {
		lowerOpen = NewSignal(cx, true)
		upperOpen = NewSignal(cx, false)
		upperHandlerTakes = NewSignal(cx, false)

		cx.OnBackPressWith(func() bool {
			rootBacks++
			return true
		}, BackOptions{})

		return View{Style: Style{FlexGrow: 1}, Children: []Node{
			Show{When: lowerOpen.Get, Then: func(*Scope) Node {
				return Modal{
					TestID: "lower-modal",
					OnRequestClose: func(string) {
						lowerCloses++
						lowerOpen.Set(false)
					},
					Children: []Node{
						Func(func(cx *Scope) Node {
							cx.OnBackPressWith(func() bool {
								lowerBacks++
								return true
							}, BackOptions{
								OnProgress: func(p BackProgress) { lowerUpdates = append(lowerUpdates, p) },
							})
							return View{Style: Style{FlexGrow: 1}}
						}),
					},
				}
			}},
			Show{When: upperOpen.Get, Then: func(*Scope) Node {
				return Modal{
					TestID: "upper-modal",
					OnRequestClose: func(string) {
						upperCloses++
						upperOpen.Set(false)
					},
					Children: []Node{
						Func(func(cx *Scope) Node {
							cx.OnBackPressWith(func() bool {
								upperBacks++
								return true
							}, BackOptions{
								Takes:      upperHandlerTakes.Get,
								OnProgress: func(p BackProgress) { upperUpdates = append(upperUpdates, p) },
							})
							return View{Style: Style{FlexGrow: 1}}
						}),
					},
				}
			}},
		}}
	})
	h.commit()

	// Start a predictive back gesture owned by lowerModal, then open upperModal mid-gesture.
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeLeft, Phase: GestureBegan, Value: 0.2})
	h.commit()
	upperOpen.Set(true)
	h.commit()

	// Moving/finishing the gesture must cancel lowerModal's gesture and close upperModal (not fire lowerBacks!).
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeLeft, Phase: GestureChanged, Value: 0.7})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack, Index: driver.BackEdgeLeft, Phase: GestureEnded, Value: 1})
	h.commit()

	wantLowerCancel := []BackProgress{
		{Edge: BackEdgeLeft, Progress: 0.2, Phase: BackGestureStart},
		{Edge: BackEdgeLeft, Progress: 0, Phase: BackGestureCancel},
	}
	if !slices.Equal(lowerUpdates, wantLowerCancel) {
		t.Fatalf("lowerUpdates when upperModal opened mid-gesture = %+v, want %+v", lowerUpdates, wantLowerCancel)
	}
	if upperCloses != 1 || lowerBacks != 0 || lowerCloses != 0 || rootBacks != 0 {
		t.Fatalf("after mid-gesture upperModal: upperCloses=%d lowerBacks=%d lowerCloses=%d rootBacks=%d, want 1/0/0/0", upperCloses, lowerBacks, lowerCloses, rootBacks)
	}

	// Re-open upperModal with its own active OnBackPressWith handler: upperModal's handler takes predictive back & EventBack, not lowerModal's.
	lowerUpdates = nil
	upperOpen.Set(true)
	upperHandlerTakes.Set(true)
	h.commit()

	h.tree.Dispatch(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeRight, Phase: GestureBegan, Value: 0.15})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackProgress, Index: driver.BackEdgeRight, Phase: GestureChanged, Value: 0.8})
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack, Index: driver.BackEdgeRight, Phase: GestureEnded, Value: 1})
	h.commit()

	if len(lowerUpdates) != 0 || lowerBacks != 0 {
		t.Fatalf("lowerModal stole back from upperModal: lowerUpdates=%+v lowerBacks=%d", lowerUpdates, lowerBacks)
	}
	if len(upperUpdates) != 3 || upperBacks != 1 || upperCloses != 1 {
		t.Fatalf("upperModal handler: updates=%+v upperBacks=%d upperCloses=%d, want 3/1/1", upperUpdates, upperBacks, upperCloses)
	}

	// Close upperModal: lowerModal's OnBackPressWith handler regains ownership immediately.
	upperHandlerTakes.Set(false)
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	h.commit()
	if upperCloses != 2 || lowerBacks != 0 {
		t.Fatalf("closing upperModal: upperCloses=%d lowerBacks=%d, want 2/0", upperCloses, lowerBacks)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	h.commit()
	if lowerBacks != 1 || lowerCloses != 0 || rootBacks != 0 {
		t.Fatalf("back in lowerModal after upperModal closed: lowerBacks=%d lowerCloses=%d rootBacks=%d, want 1/0/0", lowerBacks, lowerCloses, rootBacks)
	}
}

func TestBackPlacesCacheFollowsCoveredScreensAndRegionChildren(t *testing.T) {
	// 1. Covered stack screen (including during pageMotion's screen.under slide) invalidates backPlaces
	// and suppresses the covered screen's OnBackPressWith handler.
	var routes *Signal[[]string]
	var tick *Signal[int]
	var homeBacks int
	var homeUpdates []BackProgress

	h := newPhone(t, Environment{OS: OSAndroid}, func(cx *Scope) Node {
		routes = NewSignalFunc(cx, []string{"home"}, nil)
		tick = NewSignal(cx, 0)
		return View{Style: Style{FlexGrow: 1}, Children: []Node{
			Text{ContentFunc: func() string {
				if tick.Get()%2 == 1 {
					return "odd"
				}
				return "even"
			}},
			Stack{Style: Style{FlexGrow: 1}, Children: []Node{
				Each(routes.Get, func(r string) string { return r }, func(cx *Scope, r func() string, _ func() int) Node {
					if r() == "home" {
						cx.OnBackPressWith(func() bool {
							homeBacks++
							return true
						}, BackOptions{
							OnProgress: func(p BackProgress) { homeUpdates = append(homeUpdates, p) },
						})
					}
					return Screen{
						TestID:    r(),
						Title:     r(),
						OnDismiss: func() { routes.Set([]string{"home"}) },
						Children:  []Node{Text{Content: r()}},
					}
				}),
			}},
		}}
	})
	b := h.commit()
	if !h.tree.backTaken() {
		t.Fatal("backTaken() = false on uncovered home screen with OnBackPressWith, want true")
	}
	// Unrelated text update keeps the cached backPlaces across production commit rounds
	// (disable checkCommits momentarily, since CheckCommits runs a synthetic fullRound).
	h.tree.rt.checkCommits = false
	cached := h.tree.backPlaces
	if cached == nil {
		t.Fatal("expected backPlaces to be cached after backTaken()")
	}
	tick.Set(1)
	h.commit()
	h.tree.rt.checkCommits = true
	if h.tree.backPlaces != cached {
		t.Fatal("unrelated text update invalidated cached backPlaces")
	}
	_ = b

	// Push "detail": on Android, "home" stays shown with screen.under == true while "detail" slides in.
	routes.Set([]string{"home", "detail"})
	pushBatch := h.commit()
	homeNode := h.find("home")
	if !homeNode.screen.under {
		t.Fatal("expected home screen.under == true during Android slide push")
	}
	if h.tree.backTaken() {
		t.Fatal("backTaken() = true while home screen is covered (screen.under == true), want false")
	}
	if h.tree.activeBackHandler() != nil {
		t.Fatal("activeBackHandler() != nil while home screen is covered by sliding detail screen")
	}
	// Predictive back while detail is still sliding in must NOT wake home's OnProgress; back pops detail instead.
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeLeft, Phase: GestureBegan, Value: 0.1})
	h.commit()
	if len(homeUpdates) != 0 {
		t.Fatalf("covered home screen received OnProgress during slide: %+v", homeUpdates)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackCancelled})
	finishPage(t, h, pushBatch)
	if homeNode.screen.under {
		t.Fatal("expected home screen.under == false after slide finished")
	}
	if h.tree.backTaken() {
		t.Fatal("backTaken() = true while home screen is hidden under detail, want false")
	}

	// Pop "detail": home uncovers and its OnBackPressWith handler immediately takes back again.
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	h.commit()
	if !h.tree.backTaken() || h.tree.activeBackHandler() == nil {
		t.Fatalf("after popping detail: backTaken=%v activeBackHandler=%v, want true/non-nil", h.tree.backTaken(), h.tree.activeBackHandler())
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBack})
	if homeBacks != 1 {
		t.Fatalf("uncovered homeBacks = %d, want 1", homeBacks)
	}

	// 2. A region (Each/Show) whose scope registers OnBackPressWith while a child branch scope
	// mounts or discards a shown view beside a hidden one must invalidate backPlaces and emit ItemHistory.
	var showVisible *Signal[bool]
	h2 := newPhone(t, phone, func(cx *Scope) Node {
		showVisible = NewSignal(cx, false)
		return Show{When: func() bool { return true }, Then: func(cx *Scope) Node {
			cx.OnBackPressWith(func() bool { return true }, BackOptions{})
			return Show{
				When: showVisible.Get,
				Then: func(*Scope) Node { return View{TestID: "shown"} },
				Else: func(*Scope) Node { return View{TestID: "hidden", Style: Style{Display: DisplayNone}} },
			}
		}}
	})
	lastHistory := func(batch *driver.MountBatch) (driver.MountItem, bool) {
		for _, it := range batch.Items {
			if it.Kind == driver.ItemHistory {
				return it, true
			}
		}
		return driver.MountItem{}, false
	}
	if it, ok := lastHistory(h2.commit()); ok && it.BackTaken {
		t.Fatalf("initial hidden region sent BackTaken=true: %+v", it)
	}
	if h2.tree.backTaken() {
		t.Fatal("backTaken() = true when region holds only DisplayNone child")
	}
	showVisible.Set(true)
	if it, ok := lastHistory(h2.commit()); !ok || !it.BackTaken {
		t.Fatalf("when child branch mounted shown view: ok=%v item=%+v, want BackTaken=true", ok, it)
	}
	showVisible.Set(false)
	if it, ok := lastHistory(h2.commit()); !ok || it.BackTaken {
		t.Fatalf("when child branch returned to DisplayNone view: ok=%v item=%+v, want BackTaken=false", ok, it)
	}
}

func TestBackPreviewCarriesModalAndCancelableOverlayID(t *testing.T) {
	previewItem := func(b *driver.MountBatch) driver.MountItem {
		t.Helper()
		for _, it := range b.Items {
			if it.Kind == driver.ItemBackPreview {
				return it
			}
		}
		t.Fatal("no ItemBackPreview in commit")
		return driver.MountItem{}
	}

	// 1. Cancelable Overlay (sheet) sets Count to the overlay node ID while keeping ID/Uncovered/Scrim zero.
	var showCancelableSheet, showLockedSheet, showModal *Signal[bool]
	h := newPhone(t, phone, func(cx *Scope) Node {
		showCancelableSheet = NewSignal(cx, true)
		showLockedSheet = NewSignal(cx, false)
		showModal = NewSignal(cx, false)
		return View{Style: Style{FlexGrow: 1}, Children: []Node{
			Show{When: showCancelableSheet.Get, Then: func(*Scope) Node {
				return Overlay{
					TestID:   "sheet",
					OnCancel: func() { showCancelableSheet.Set(false) },
					Children: []Node{View{Style: Style{Height: Pt(200)}}},
				}
			}},
			Show{When: showLockedSheet.Get, Then: func(*Scope) Node {
				return Overlay{
					TestID:   "locked-sheet",
					Children: []Node{View{Style: Style{Height: Pt(200)}}},
				}
			}},
			Show{When: showModal.Get, Then: func(*Scope) Node {
				return Modal{
					TestID:         "modal",
					OnRequestClose: func(string) { showModal.Set(false) },
					Children:       []Node{View{Style: Style{FlexGrow: 1}}},
				}
			}},
		}}
	})
	h.commit()

	h.tree.Dispatch(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeLeft, Phase: GestureBegan, Value: 0})
	it := previewItem(h.commit())
	if it.ID != 0 || it.Uncovered != 0 || it.Scrim != 0 || it.Count != uint32(h.find("sheet").id) {
		t.Fatalf("sheet back preview = %+v, want Count=%d with zero stack IDs", it, h.find("sheet").id)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackCancelled, Index: driver.BackEdgeLeft, Phase: GestureCancelled})
	h.commit()

	// 2. Non-cancelable Overlay leaves Count zero.
	showCancelableSheet.Set(false)
	showLockedSheet.Set(true)
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeLeft, Phase: GestureBegan, Value: 0})
	if it := previewItem(h.commit()); it.Count != 0 {
		t.Fatalf("non-cancelable sheet back preview = %+v, want Count=0", it)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackCancelled, Index: driver.BackEdgeLeft, Phase: GestureCancelled})
	h.commit()

	// 3. Cancelable Modal sets Count to the modal node ID.
	showLockedSheet.Set(false)
	showModal.Set(true)
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventBackStarted, Index: driver.BackEdgeRight, Phase: GestureBegan, Value: 0})
	it = previewItem(h.commit())
	if it.ID != 0 || it.Uncovered != 0 || it.Scrim != 0 || it.Count != uint32(h.find("modal").id) {
		t.Fatalf("modal back preview = %+v, want Count=%d with zero stack IDs", it, h.find("modal").id)
	}
}
