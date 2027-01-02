//go:build ios

package ios

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// Interactive back-gesture previews for BackOptions.Preview on iOS: a leading-
// edge UIPanGestureRecognizer on the surface (gated in shouldReceiveTouch: to
// the leading edge band — left in LTR, right in RTL — so it works on inset
// embedded NSGoView hosts, Split View columns, and simulator HID tests where
// UIKit's UIScreenEdgePanGestureRecognizer drops synthetic touches) queries
// core with EventBackStarted when an active BackOptions.Preview handler owns
// back (ItemHistory.BackPreview), then moves the named moving, uncovered, and
// scrim layers smoothly on the main thread with native iOS pop feel (1:1 slide,
// parallax/restoration, scrim fade, and subtle leading-edge shadow). Releasing
// past the commit threshold or flick velocity finishes the transition and
// dispatches EventBack(ID: moving) so core runs BackOptions.Previewed; aborting
// eases back to 0 and dispatches EventBackCancelled.

const backPreviewQueryTimeout = 100 * time.Millisecond

var (
	classBackPreviewDelegate objc.Class
	backPreviewDelegate      objc.ID
	backPreviewSurfaces      = map[objc.ID]*surface{}

	selBackPreviewAction  = sel("nsgoBackPreview:")
	selRemoveAnimForKey   = sel("removeAnimationForKey:")
	selSetLayerOpacity    = sel("setOpacity:")
	selSetShadowColorBP   = sel("setShadowColor:")
	selSetShadowOffsetBP  = sel("setShadowOffset:")
	selSetShadowRadiusBP  = sel("setShadowRadius:")
	selSetShadowOpacityBP = sel("setShadowOpacity:")
)

type backPreviewState struct {
	recognizer objc.ID
	enabled    bool

	active   bool
	settling backPreviewSettle

	movingID, uncoveredID, scrimID driver.NodeID
	moving, uncovered, scrim       *view

	width            float64
	rtl              bool
	progress         float64
	movingBase       driver.Transform
	uncoveredBase    driver.Transform
	scrimBaseOpacity float32
	movingHasShadow  bool
	shadowInstalled  bool

	// Committed views held until Previewed removes/restyles them or
	// ItemBackUnhandled restores them.
	committedMoving    *view
	committedUncovered *view
	committedScrim     *view

	// Bounded main-thread wait for ItemBackPreview when the edge swipe begins.
	waitActive atomic.Bool
	waitMu     sync.Mutex
	waitCh     chan driver.MountItem
}

func registerBackPreview() {
	classBackPreviewDelegate = register("NsgoBackPreviewDelegate", apple.Class("NSObject"),
		[]*objc.Protocol{objc.GetProtocol("UIGestureRecognizerDelegate")}, []objc.MethodDef{
			{Cmd: selBackPreviewAction, Fn: func(_ objc.ID, _ objc.SEL, r objc.ID) {
				if s := backPreviewSurfaces[r]; s != nil {
					s.handleBackPreviewGesture(r)
				}
			}},
			{Cmd: selShouldReceive, Fn: func(_ objc.ID, _ objc.SEL, r, touch objc.ID) bool {
				s := backPreviewSurfaces[r]
				if s == nil || !s.backPreview.enabled || s.closed || s.engine == nil || s.fingers.blockView != nil {
					return false
				}
				p := objc.Send[apple.CGPoint](touch, selLocationInView, s.native)
				w := objc.Send[apple.CGRect](s.native, selBounds).Size.Width
				return backPreviewTouchAtEdge(p.X, w, s.rtl)
			}},
			{Cmd: selShouldBegin, Fn: func(_ objc.ID, _ objc.SEL, r objc.ID) bool {
				s := backPreviewSurfaces[r]
				if s == nil {
					return false
				}
				return s.backPreviewShouldBegin(r)
			}},
			{Cmd: selShouldBeRequired, Fn: func(_ objc.ID, _ objc.SEL, r, other objc.ID) bool {
				s := backPreviewSurfaces[r]
				if s == nil || r != s.backPreview.recognizer {
					return false
				}
				return isNavPopGesture(other)
			}},
			{Cmd: selShouldSimul, Fn: func(_ objc.ID, _ objc.SEL, _, _ objc.ID) bool {
				return false
			}},
		})
	backPreviewDelegate = objc.ID(classBackPreviewDelegate).Send(selNew)
}

func isNavPopGesture(r objc.ID) bool {
	if r == 0 {
		return false
	}
	if st := navStacks[r]; st != nil && (r == st.nav.Send(selPopGesture) || r == st.contentPop) {
		return true
	}
	if sp := splitsOf[r]; sp != nil && sp.compactNav != 0 && (r == sp.compactNav.Send(selPopGesture) || r == sp.compactContentPop) {
		return true
	}
	return false
}

func isBackPreviewGesture(r objc.ID) bool {
	return r != 0 && backPreviewSurfaces[r] != nil
}

// addBackPreviewGesture attaches the leading-edge recognizer to s.native.
func (s *surface) addBackPreviewGesture() {
	if onTV() || s.native == 0 || s.backPreview.recognizer != 0 {
		return
	}
	cls := apple.Class("UIPanGestureRecognizer")
	if cls == 0 {
		return
	}
	r := objc.ID(cls).Send(selAlloc).Send(sel("initWithTarget:action:"), backPreviewDelegate, selBackPreviewAction)
	r.Send(sel("setMaximumNumberOfTouches:"), 1)
	r.Send(selSetDeleg, backPreviewDelegate)
	r.Send(selSetEnabled, s.backPreview.enabled)
	s.native.Send(sel("addGestureRecognizer:"), r)
	r.Send(selRelease)
	s.backPreview.recognizer = r
	backPreviewSurfaces[r] = s
}

// closeBackPreview detaches the edge recognizer and cancels any active preview.
func (s *surface) closeBackPreview() {
	s.cancelBackPreview(false)
	s.clearCommittedBackPreview(false)
	if r := s.backPreview.recognizer; r != 0 {
		delete(backPreviewSurfaces, r)
		r.Send(selSetDeleg, objc.ID(0))
		if s.native != 0 {
			s.native.Send(sel("removeGestureRecognizer:"), r)
		}
		s.backPreview.recognizer = 0
	}
	s.backPreview.enabled = false
}

// resetBackPreview clears per-app preview state between test host runs.
func (s *surface) resetBackPreview() {
	s.cancelBackPreview(false)
	s.clearCommittedBackPreview(false)
	s.setBackPreviewEnabled(false)
	s.syncBackPreviewDirection()
}

// setBackPreviewEnabled enables or disables the surface's edge pan recognizer
// according to ItemHistory.BackPreview.
func (s *surface) setBackPreviewEnabled(enabled bool) {
	bp := &s.backPreview
	if bp.enabled == enabled {
		return
	}
	bp.enabled = enabled
	if !enabled && (bp.active || bp.settling.Active) {
		s.cancelBackPreview(true)
	}
	if bp.recognizer != 0 {
		bp.recognizer.Send(selSetEnabled, enabled)
	}
}

// syncBackPreviewDirection cancels any in-flight preview if layout direction
// changed mid-gesture; shouldReceiveTouch reads s.rtl live for each touch.
func (s *surface) syncBackPreviewDirection() {
	bp := &s.backPreview
	if (bp.active || bp.settling.Active) && bp.rtl != s.rtl {
		s.cancelBackPreview(true)
	}
}

func (bp *backPreviewState) isBusy() bool {
	return bp.active || bp.settling.Active
}

func (bp *backPreviewState) ownsView(v *view) bool {
	if v == nil || (!bp.active && !bp.settling.Active) {
		return false
	}
	return v == bp.moving || v == bp.uncovered || v == bp.scrim
}

// deliverBackPreviewWait wakes a pending gestureRecognizerShouldBegin query
// from the engine goroutine as soon as ItemBackPreview is committed.
func (s *surface) deliverBackPreviewWait(b *driver.MountBatch) {
	for _, it := range b.Items {
		if it.Kind != driver.ItemBackPreview {
			continue
		}
		bp := &s.backPreview
		bp.waitMu.Lock()
		ch := bp.waitCh
		bp.waitCh = nil
		bp.waitActive.Store(false)
		bp.waitMu.Unlock()
		if ch != nil {
			ch <- it
		}
		return
	}
}

func (s *surface) queryBackPreview() (driver.MountItem, bool) {
	bp := &s.backPreview
	ch := make(chan driver.MountItem, 1)
	bp.waitMu.Lock()
	bp.waitCh = ch
	bp.waitActive.Store(true)
	bp.waitMu.Unlock()
	defer func() {
		bp.waitMu.Lock()
		if bp.waitCh == ch {
			bp.waitCh = nil
			bp.waitActive.Store(false)
		}
		bp.waitMu.Unlock()
	}()

	s.engine.Dispatch(driver.Event{Kind: driver.EventBackStarted})
	timer := time.NewTimer(backPreviewQueryTimeout)
	defer timer.Stop()
	select {
	case it := <-ch:
		return it, true
	case <-s.engine.Stopping():
		return driver.MountItem{}, false
	case <-timer.C:
		return driver.MountItem{}, false
	}
}

func (s *surface) backPreviewShouldBegin(r objc.ID) bool {
	if onTV() || s.closed || s.engine == nil || !s.backPreview.enabled {
		return false
	}
	if s.fingers.blockView != nil {
		return false
	}
	for _, st := range s.navs {
		if st.moving || st.swiping || st.fading {
			return false
		}
	}
	tr := objc.Send[apple.CGPoint](r, selTranslation, s.native)
	vel := objc.Send[apple.CGPoint](r, selVelocity, s.native)
	if !backPreviewShouldBeginDrag(tr.X, tr.Y, vel.X, vel.Y, s.rtl) {
		return false
	}
	if s.backPreview.active {
		s.cancelBackPreviewState(false, true)
	}
	if s.backPreview.settling.Active {
		s.finishBackPreviewSettle()
	}
	it, ok := s.queryBackPreview()
	if !ok || !isBackPreviewItem(it) {
		if s.engine != nil {
			s.engine.Dispatch(driver.Event{Kind: driver.EventBackCancelled})
		}
		return false
	}
	if !s.armBackPreview(it) {
		if s.engine != nil {
			s.engine.Dispatch(driver.Event{Kind: driver.EventBackCancelled})
		}
		return false
	}
	return true
}

func (s *surface) settleBackPreviewStyle(v *view) {
	if v == nil || v.native == 0 {
		return
	}
	if v.transformTr != nil {
		v.transformTr = nil
		if v.effectTr == nil {
			delete(s.transitions, v)
		}
		apple.WithoutAnimation(v.restyle)
	}
	if v.layer == 0 {
		v.layer = objc.ID(apple.Msg(v.native, selLayer))
	}
	if v.layer != 0 {
		for _, key := range []string{"nsgo.transform", "nsgo.opacity"} {
			v.layer.Send(selRemoveAnimForKey, apple.NSString(key))
		}
	}
}

func (s *surface) armBackPreview(it driver.MountItem) bool {
	moving := s.viewOf(it.ID)
	uncovered := s.viewOf(it.Uncovered)
	if moving == nil || uncovered == nil || moving == uncovered {
		return false
	}
	if moving.native == 0 || uncovered.native == 0 ||
		moving.native.Send(selSuperview) == 0 || uncovered.native.Send(selSuperview) == 0 {
		return false
	}
	var scrim *view
	if it.Scrim != 0 {
		if sc := s.viewOf(it.Scrim); sc != nil && sc != moving && sc != uncovered && sc.native != 0 && sc.native.Send(selSuperview) != 0 {
			scrim = sc
		}
	}
	s.clearCommittedBackPreview(false)
	s.settleBackPreviewStyle(moving)
	s.settleBackPreviewStyle(uncovered)
	if scrim != nil {
		s.settleBackPreviewStyle(scrim)
	}
	width := float64(moving.frame.Size.Width)
	if width <= 0 {
		width = objc.Send[apple.CGRect](moving.native, selBounds).Size.Width
	}
	if width <= 0 && s.native != 0 {
		width = objc.Send[apple.CGRect](s.native, selBounds).Size.Width
	}
	if width <= 0 {
		return false
	}
	bp := &s.backPreview
	bp.active = true
	bp.settling = backPreviewSettle{}
	bp.movingID = moving.id
	bp.uncoveredID = uncovered.id
	if scrim != nil {
		bp.scrimID = scrim.id
	} else {
		bp.scrimID = 0
	}
	bp.moving = moving
	bp.uncovered = uncovered
	bp.scrim = scrim
	bp.width = width
	bp.rtl = s.rtl
	bp.progress = 0
	bp.shadowInstalled = false
	bp.captureBases()
	return true
}

func viewStyleHasShadow(st *driver.ViewStyle) bool {
	if st == nil {
		return false
	}
	if st.ShadowColor != 0 {
		return true
	}
	if st.Effects != nil {
		_, _, _, shadows := driver.SplitFilters(st.Effects.Filters)
		return len(shadows) > 0
	}
	return false
}

func (bp *backPreviewState) captureBases() {
	if v := bp.moving; v != nil {
		st := v.drawnStyle()
		bp.movingBase = st.Transform
		bp.movingHasShadow = viewStyleHasShadow(st)
		v.transformed = true
	}
	if v := bp.uncovered; v != nil {
		bp.uncoveredBase = v.drawnStyle().Transform
		v.transformed = true
	}
	if v := bp.scrim; v != nil {
		bp.scrimBaseOpacity = apple.LayerOpacity(v.drawnStyle())
	} else {
		bp.scrimBaseOpacity = 0
	}
}

// applyBackPreviewItem handles an ItemBackPreview delivered in a MountBatch
// while a back preview gesture is active (ignoring the echo of the already-
// armed item, switching targets if updated, or cancelling if cleared).
func (s *surface) applyBackPreviewItem(it driver.MountItem) {
	bp := &s.backPreview
	if !bp.active {
		return
	}
	if it.ID == bp.movingID && it.Uncovered == bp.uncoveredID && it.Scrim == bp.scrimID {
		return
	}
	if !isBackPreviewItem(it) {
		s.cancelBackPreview(false)
		return
	}
	progress := bp.progress
	s.restoreBackPreviewViews(bp.moving, bp.uncovered, bp.scrim, bp.shadowInstalled)
	bp.shadowInstalled = false
	if !s.armBackPreview(it) {
		bp.active = false
		bp.clearTargets()
		s.abortBackPreviewRecognizer()
		return
	}
	bp.progress = progress
	bp.applyVisual()
}

func (s *surface) handleBackPreviewGesture(r objc.ID) {
	bp := &s.backPreview
	state := objc.Send[int](r, selState)
	if !bp.active {
		return
	}
	tr := objc.Send[apple.CGPoint](r, selTranslation, s.native)
	vel := objc.Send[apple.CGPoint](r, selVelocity, s.native)
	switch state {
	case stateBegan, stateChanged:
		bp.progress = backPreviewProgress(tr.X, bp.width, bp.rtl)
		bp.applyVisual()
	case stateEnded, stateCancelled, stateFailed:
		if state == stateEnded {
			bp.progress = backPreviewProgress(tr.X, bp.width, bp.rtl)
		}
		cancelled := state != stateEnded
		commit := backPreviewShouldCommit(cancelled, bp.progress, vel.X, bp.rtl)
		bp.active = false
		bp.settling = newBackPreviewSettle(bp.progress, commit, s.motionReduced(), s.clock())
		if bp.settling.Duration <= 0 {
			bp.progress = bp.settling.To
			bp.applyVisual()
			s.finishBackPreviewSettle()
			return
		}
		bp.applyVisual()
		s.startTicking()
	}
}

func (bp *backPreviewState) applyVisual() {
	if !bp.active && !bp.settling.Active {
		return
	}
	vis := backPreviewVisualAt(
		bp.progress, bp.width, bp.rtl,
		float64(bp.movingBase.TranslateX),
		float64(bp.uncoveredBase.TranslateX),
		bp.scrimBaseOpacity,
		bp.movingHasShadow,
	)
	apple.WithoutAnimation(func() {
		if v := bp.moving; v != nil && v.native != 0 {
			if v.layer == 0 {
				v.layer = objc.ID(apple.Msg(v.native, selLayer))
			}
			tr := bp.movingBase
			tr.TranslateX = driver.Points(vis.MovingX)
			apple.SetTransformGeometry(v.layer, tr, &v.layerGeom)
			if !bp.movingHasShadow && v.layer != 0 {
				if !bp.shadowInstalled {
					ref := apple.CGColor(driver.RGB(0x000000))
					apple.Msg(v.layer, selSetShadowColorBP, ref)
					apple.Release(ref)
					bp.shadowInstalled = true
				}
				apple.MsgSetSize(v.layer, selSetShadowOffsetBP, apple.CGSize{Width: vis.ShadowOffsetX, Height: 0})
				apple.MsgSetFloat64(v.layer, selSetShadowRadiusBP, vis.ShadowRadius)
				apple.MsgSetFloat32(v.layer, selSetShadowOpacityBP, vis.ShadowOpacity)
			}
		}
		if v := bp.uncovered; v != nil && v.native != 0 {
			if v.layer == 0 {
				v.layer = objc.ID(apple.Msg(v.native, selLayer))
			}
			tr := bp.uncoveredBase
			tr.TranslateX = driver.Points(vis.UncoveredX)
			apple.SetTransformGeometry(v.layer, tr, &v.layerGeom)
		}
		if v := bp.scrim; v != nil && v.native != 0 {
			if v.layer == 0 {
				v.layer = objc.ID(apple.Msg(v.native, selLayer))
			}
			apple.MsgSetFloat32(v.layer, selSetLayerOpacity, vis.ScrimOpacity)
		}
	})
}

// stepBackPreview advances an active commit/cancel settle animation on the
// surface's CADisplayLink.
func (s *surface) stepBackPreview(now time.Duration) {
	bp := &s.backPreview
	if !bp.settling.Active {
		return
	}
	p, done := bp.settling.at(now)
	bp.progress = p
	bp.applyVisual()
	if done {
		s.finishBackPreviewSettle()
	}
}

func (s *surface) finishBackPreviewSettle() {
	bp := &s.backPreview
	if !bp.settling.Active {
		return
	}
	commit := bp.settling.Commit
	moving, uncovered, scrim := bp.moving, bp.uncovered, bp.scrim
	movingID := bp.movingID
	shadowInstalled := bp.shadowInstalled
	bp.settling = backPreviewSettle{}
	bp.active = false
	bp.shadowInstalled = false
	bp.clearTargets()

	if !commit {
		s.restoreBackPreviewViews(moving, uncovered, scrim, shadowInstalled)
		if s.engine != nil && !s.closed {
			s.engine.Dispatch(driver.Event{Kind: driver.EventBackCancelled})
		}
		return
	}

	// Committed: hide moving until Previewed removes or restyles it, reset
	// moving's transform/shadow while hidden so it is never left off-screen if
	// reused, and leave uncovered at rest (0) and scrim faded out (0) while
	// syncing v.drawn to the live CALayer values so any subsequent ItemViewStyle
	// diffs accurately against what is on screen.
	apple.WithoutAnimation(func() {
		if moving != nil && s.isLiveView(moving) {
			apple.Msg(moving.native, selSetHidden, 1)
			moving.backPreviewHidden = true
			restoreBackPreviewLayer(moving, shadowInstalled)
		}
		if uncovered != nil && s.isLiveView(uncovered) {
			cp := *uncovered.drawnStyle()
			cp.Transform.TranslateX = 0
			uncovered.drawn = &cp
		}
		if scrim != nil && s.isLiveView(scrim) {
			cp := *scrim.drawnStyle()
			cp.Opacity = 0
			scrim.drawn = &cp
		}
	})
	bp.committedMoving = moving
	bp.committedUncovered = uncovered
	bp.committedScrim = scrim
	if s.engine != nil && !s.closed && movingID != 0 {
		s.engine.Dispatch(driver.Event{Kind: driver.EventBack, ID: movingID})
	}
}

// cancelBackPreview aborts any active drag or settle animation and restores
// all preview layers to their committed styles.
func (s *surface) cancelBackPreview(notify bool) {
	s.cancelBackPreviewState(true, notify)
}

func (s *surface) cancelBackPreviewState(abortRecognizer, notify bool) {
	bp := &s.backPreview
	if !bp.active && !bp.settling.Active {
		return
	}
	moving, uncovered, scrim := bp.moving, bp.uncovered, bp.scrim
	shadowInstalled := bp.shadowInstalled
	wasActive := bp.active
	bp.active = false
	bp.settling = backPreviewSettle{}
	bp.shadowInstalled = false
	bp.clearTargets()
	if wasActive && abortRecognizer {
		s.abortBackPreviewRecognizer()
	}
	s.restoreBackPreviewViews(moving, uncovered, scrim, shadowInstalled)
	if notify && s.engine != nil && !s.closed {
		s.engine.Dispatch(driver.Event{Kind: driver.EventBackCancelled})
	}
}

func (s *surface) abortBackPreviewRecognizer() {
	r := s.backPreview.recognizer
	if r == 0 {
		return
	}
	if objc.Send[bool](r, sel("isEnabled")) {
		r.Send(selSetEnabled, false)
		r.Send(selSetEnabled, s.backPreview.enabled)
	}
}

func restoreBackPreviewLayer(v *view, clearShadow bool) {
	if v == nil || v.native == 0 {
		return
	}
	if v.layer == 0 {
		v.layer = objc.ID(apple.Msg(v.native, selLayer))
	}
	if v.layer == 0 {
		return
	}
	if clearShadow {
		apple.MsgSetFloat32(v.layer, selSetShadowOpacityBP, 0)
	}
	v.restyle()
	st := v.drawnStyle()
	apple.SetTransformGeometry(v.layer, st.Transform, &v.layerGeom)
	apple.MsgSetFloat32(v.layer, selSetLayerOpacity, apple.LayerOpacity(st))
}

func (s *surface) restoreBackPreviewViews(moving, uncovered, scrim *view, shadowInstalled bool) {
	apple.WithoutAnimation(func() {
		if moving != nil && s.isLiveView(moving) {
			restoreBackPreviewLayer(moving, shadowInstalled)
		}
		if uncovered != nil && s.isLiveView(uncovered) {
			restoreBackPreviewLayer(uncovered, false)
		}
		if scrim != nil && s.isLiveView(scrim) {
			restoreBackPreviewLayer(scrim, false)
		}
	})
}

// clearCommittedBackPreview clears post-commit references; when restore is true
// (e.g. on ItemBackUnhandled), any still-live views are unhidden and restyled.
func (s *surface) clearCommittedBackPreview(restore bool) {
	bp := &s.backPreview
	moving, uncovered, scrim := bp.committedMoving, bp.committedUncovered, bp.committedScrim
	bp.committedMoving, bp.committedUncovered, bp.committedScrim = nil, nil, nil
	if !restore {
		if moving != nil {
			moving.backPreviewHidden = false
		}
		return
	}
	apple.WithoutAnimation(func() {
		if moving != nil && s.isLiveView(moving) {
			if moving.backPreviewHidden {
				moving.backPreviewHidden = false
				var hidden uintptr
				if moving.viewStyle().Hidden {
					hidden = 1
				}
				apple.Msg(moving.native, selSetHidden, hidden)
			}
			restoreBackPreviewLayer(moving, false)
		}
		if uncovered != nil && s.isLiveView(uncovered) {
			restoreBackPreviewLayer(uncovered, false)
		}
		if scrim != nil && s.isLiveView(scrim) {
			restoreBackPreviewLayer(scrim, false)
		}
	})
}

// backPreviewViewRemoved cleans up when a view participating in a back preview
// is removed from the tree or deleted.
func (s *surface) backPreviewViewRemoved(v *view) {
	if v == nil {
		return
	}
	bp := &s.backPreview
	if bp.committedMoving == v {
		bp.committedMoving = nil
		v.backPreviewHidden = false
	}
	if bp.committedUncovered == v {
		bp.committedUncovered = nil
	}
	if bp.committedScrim == v {
		bp.committedScrim = nil
	}
	if !bp.active && !bp.settling.Active {
		return
	}
	if v == bp.scrim {
		bp.scrim = nil
		bp.scrimID = 0
		bp.scrimBaseOpacity = 0
		return
	}
	if v == bp.moving || v == bp.uncovered {
		if v == bp.moving {
			bp.moving = nil
		}
		if v == bp.uncovered {
			bp.uncovered = nil
		}
		s.cancelBackPreview(true)
	}
}

// backPreviewViewRestyled re-captures the updated base style of a view owned by
// an active or settling back preview and re-applies the live preview visual so
// background commits cannot cause a 1-frame flicker.
func (s *surface) backPreviewViewRestyled(v *view) {
	bp := &s.backPreview
	if !bp.ownsView(v) {
		return
	}
	if v.transformTr != nil {
		v.transformTr = nil
		if v.effectTr == nil {
			delete(s.transitions, v)
		}
	}
	if v.layer != 0 {
		for _, key := range []string{"nsgo.transform", "nsgo.opacity"} {
			v.layer.Send(selRemoveAnimForKey, apple.NSString(key))
		}
	}
	if v == bp.moving {
		st := v.drawnStyle()
		bp.movingBase = st.Transform
		hadShadow := bp.movingHasShadow
		bp.movingHasShadow = viewStyleHasShadow(st)
		if !hadShadow && bp.movingHasShadow {
			bp.shadowInstalled = false
		}
	}
	if v == bp.uncovered {
		bp.uncoveredBase = v.drawnStyle().Transform
	}
	if v == bp.scrim {
		bp.scrimBaseOpacity = apple.LayerOpacity(v.drawnStyle())
	}
	bp.applyVisual()
}

func (bp *backPreviewState) clearTargets() {
	bp.moving, bp.uncovered, bp.scrim = nil, nil, nil
	bp.movingID, bp.uncoveredID, bp.scrimID = 0, 0, 0
	bp.progress = 0
}

func (s *surface) isLiveView(v *view) bool {
	return v != nil && int(v.id) < len(s.views) && s.views[v.id] == v && v.native != 0
}
