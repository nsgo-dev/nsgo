//go:build ios && nsgotest

package ios

import (
	"math"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func keyboardViewRectInRoot(st *keyboardControllerState, root objc.ID, testID string) (apple.CGRect, bool) {
	if st == nil || st.surface == nil {
		return apple.CGRect{}, false
	}
	for _, v := range st.surface.views {
		if v == nil || v.viewProps().TestID != testID || v.native == 0 || v.native.Send(sel("window")) == 0 {
			continue
		}
		b := objc.Send[apple.CGRect](v.native, selBounds)
		return objc.Send[apple.CGRect](root, sel("convertRect:fromView:"), b, v.native), true
	}
	return apple.CGRect{}, false
}

// TestKeyboardExtensionSurfaceFollowsControllerBounds verifies that an iOS
// keyboard extension's surface matches its controller view's bounds once UIKit
// lays out a view that starts without a size, and updates again whenever the
// view changes size (https://github.com/nsgo-dev/nsgo/issues/7886).
func TestKeyboardExtensionSurfaceFollowsControllerBounds(t *testing.T) {
	var (
		prevFactory keyboardSessionFactory
		prevOpts    driver.KeyboardRuntimeOptions
		ctrl        objc.ID
		root        objc.ID
		window      objc.ID
		st          *keyboardControllerState
	)
	keyboardMu.Lock()
	prevFactory, prevOpts = keyboardFactory, keyboardOpts
	keyboardMu.Unlock()

	t.Cleanup(func() {
		onMainSync(func() {
			pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
			if ctrl != 0 {
				ctrl.Send(sel("viewWillDisappear:"), false)
			}
			if root != 0 {
				root.Send(selRemoveFromSuperview)
			}
			if ctrl != 0 {
				ctrl.Send(selRelease)
				ctrl = 0
			}
			if window != 0 {
				window.Send(selRelease)
				window = 0
			}
			pool.Send(sel("drain"))
		})
		keyboardMu.Lock()
		keyboardFactory, keyboardOpts = prevFactory, prevOpts
		keyboardMu.Unlock()
	})

	const padding = 6.0
	qwerty := []string{"q", "w", "e", "r", "t", "y", "u", "i", "o", "p"}
	factory := func(driver.KeyboardProxy) (engine.App, engine.HostOptions, driver.KeyboardSessionHandler) {
		app := func(*core.Scope) core.Node {
			keys := make([]core.Node, 0, len(qwerty))
			for _, letter := range qwerty {
				keys = append(keys, core.View{
					TestID: "key-" + letter,
					Style: core.Style{
						FlexGrow: 1,
						Height:   core.Pt(40),
					},
					Children: []core.Node{core.Text{Content: letter}},
				})
			}
			return core.View{
				TestID: "keyboard-root",
				Style: core.Style{
					Width:   core.Pct(100),
					Height:  core.Pct(100),
					Padding: core.All(core.Points(padding)),
					Gap:     6,
				},
				Children: []core.Node{
					core.View{
						Style:    core.Style{Direction: core.Row, Gap: 4},
						Children: keys,
					},
				},
			}
		}
		return app, engine.HostOptions{}, driver.KeyboardSessionHandler{}
	}

	var initialRootBounds apple.CGRect
	onMainSync(func() {
		keyboardMu.Lock()
		keyboardFactory = factory
		keyboardOpts = driver.KeyboardRuntimeOptions{
			ID:            "dev.nsgo.keyboardtest",
			DefaultHeight: 260,
		}
		keyboardMu.Unlock()

		registerKeyboardController()
		ctrl = objc.ID(apple.Class(KeyboardExtensionPrincipalClass)).Send(selNew)
		// Trigger loadView and viewDidLoad while the controller's view has not been laid out yet.
		root = ctrl.Send(sel("view"))
		initialRootBounds = objc.Send[apple.CGRect](root, selBounds)
		st = keyboardStates[ctrl]

		window = objc.ID(apple.Class("UIWindow")).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 0, 900, 900))
		window.Send(selAddSubview, root)
		ctrl.Send(sel("viewWillAppear:"), false)
	})

	if st == nil || st.surface == nil {
		t.Fatal("keyboardViewDidLoad did not create a surface")
	}
	if initialRootBounds.Size.Width != 0 || initialRootBounds.Size.Height != 0 {
		t.Fatalf("expected controller view to start without a size, got %+v", initialRootBounds)
	}

	assertLayout := func(name string, width, height float64) {
		t.Helper()
		onMainSync(func() {
			root.Send(selSetFrame, apple.Rect(0, 0, width, height))
			root.Send(selSetNeedsLayout)
			root.Send(sel("layoutIfNeeded"))
		})

		var (
			surfFrame   apple.CGRect
			surfBounds  apple.CGRect
			rootRect    apple.CGRect
			lastKeyRect apple.CGRect
			gotRoot     bool
			gotLastKey  bool
		)
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			onMainSync(func() {
				surfFrame = objc.Send[apple.CGRect](st.surface.native, sel("frame"))
				surfBounds = objc.Send[apple.CGRect](st.surface.native, selBounds)
				rootRect, gotRoot = keyboardViewRectInRoot(st, root, "keyboard-root")
				lastKeyRect, gotLastKey = keyboardViewRectInRoot(st, root, "key-p")
			})
			if math.Abs(surfFrame.Origin.X) <= 0.5 &&
				math.Abs(surfFrame.Origin.Y) <= 0.5 &&
				math.Abs(surfFrame.Size.Width-width) <= 0.5 &&
				math.Abs(surfFrame.Size.Height-height) <= 0.5 &&
				gotRoot &&
				math.Abs(rootRect.Size.Width-width) <= 1 &&
				math.Abs(rootRect.Size.Height-height) <= 1 &&
				gotLastKey &&
				math.Abs((lastKeyRect.Origin.X+lastKeyRect.Size.Width)-(width-padding)) <= 1 {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("%s (%gx%g): surface frame=%+v bounds=%+v keyboard-root=%+v (ok=%v) key-p=%+v (ok=%v)",
			name, width, height, surfFrame, surfBounds, rootRect, gotRoot, lastKeyRect, gotLastKey)
	}

	// Portrait iPhone XR (414pt), landscape/wide (896pt), and narrower portrait (390pt).
	assertLayout("initial iPhone XR layout", 414, 252)
	assertLayout("landscape resize", 896, 198)
	assertLayout("portrait resize", 390, 260)
}

// TestKeyboardExtensionSurfaceFollowsAutoLayoutAndSetHeight verifies that an
// Auto Layout-hosted keyboard controller view that starts at 0x0 sizes its
// surface to the constrained width and updates when SetHeight changes the
// controller's height constraint.
func TestKeyboardExtensionSurfaceFollowsAutoLayoutAndSetHeight(t *testing.T) {
	var (
		prevFactory keyboardSessionFactory
		prevOpts    driver.KeyboardRuntimeOptions
		ctrl        objc.ID
		root        objc.ID
		window      objc.ID
		st          *keyboardControllerState
		proxyRef    driver.KeyboardProxy
	)
	keyboardMu.Lock()
	prevFactory, prevOpts = keyboardFactory, keyboardOpts
	keyboardMu.Unlock()

	t.Cleanup(func() {
		onMainSync(func() {
			pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
			if ctrl != 0 {
				ctrl.Send(sel("viewWillDisappear:"), false)
			}
			if root != 0 {
				root.Send(selRemoveFromSuperview)
			}
			if ctrl != 0 {
				ctrl.Send(selRelease)
				ctrl = 0
			}
			if window != 0 {
				window.Send(selRelease)
				window = 0
			}
			pool.Send(sel("drain"))
		})
		keyboardMu.Lock()
		keyboardFactory, keyboardOpts = prevFactory, prevOpts
		keyboardMu.Unlock()
	})

	factory := func(proxy driver.KeyboardProxy) (engine.App, engine.HostOptions, driver.KeyboardSessionHandler) {
		proxyRef = proxy
		app := func(*core.Scope) core.Node {
			return core.View{
				TestID: "keyboard-root",
				Style: core.Style{
					Width:  core.Pct(100),
					Height: core.Pct(100),
				},
			}
		}
		return app, engine.HostOptions{}, driver.KeyboardSessionHandler{}
	}

	var widthConstraint, hostHeightConstraint objc.ID
	var initialRootBounds apple.CGRect
	onMainSync(func() {
		keyboardMu.Lock()
		keyboardFactory = factory
		keyboardOpts = driver.KeyboardRuntimeOptions{
			ID:            "dev.nsgo.keyboardtest.autolayout",
			DefaultHeight: 260,
		}
		keyboardMu.Unlock()

		registerKeyboardController()
		ctrl = objc.ID(apple.Class(KeyboardExtensionPrincipalClass)).Send(selNew)
		root = ctrl.Send(sel("view"))
		initialRootBounds = objc.Send[apple.CGRect](root, selBounds)
		st = keyboardStates[ctrl]

		window = objc.ID(apple.Class("UIWindow")).Send(selAlloc).Send(selInitWithFrame, apple.Rect(0, 0, 900, 956))
		root.Send(sel("setTranslatesAutoresizingMaskIntoConstraints:"), false)
		window.Send(selAddSubview, root)
		root.Send(sel("leadingAnchor")).Send(sel("constraintEqualToAnchor:"), window.Send(sel("leadingAnchor"))).Send(sel("setActive:"), true)
		root.Send(sel("bottomAnchor")).Send(sel("constraintEqualToAnchor:"), window.Send(sel("bottomAnchor"))).Send(sel("setActive:"), true)
		widthConstraint = root.Send(sel("widthAnchor")).Send(sel("constraintEqualToConstant:"), 440.0)
		widthConstraint.Send(sel("setActive:"), true)
		hostHeightConstraint = root.Send(sel("heightAnchor")).Send(sel("constraintEqualToConstant:"), 260.0)
		hostHeightConstraint.Send(sel("setActive:"), true)

		ctrl.Send(sel("viewWillAppear:"), false)
		window.Send(selSetNeedsLayout)
		window.Send(sel("layoutIfNeeded"))
	})

	if st == nil || st.surface == nil || proxyRef == nil {
		t.Fatal("keyboardViewDidLoad did not initialize surface and proxy")
	}
	if initialRootBounds.Size.Width != 0 || initialRootBounds.Size.Height != 0 {
		t.Fatalf("expected controller view to start without a size, got %+v", initialRootBounds)
	}

	waitSize := func(name string, wantW, wantH float64) {
		t.Helper()
		var surfFrame, rootRect apple.CGRect
		var gotRoot bool
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			onMainSync(func() {
				window.Send(sel("layoutIfNeeded"))
				surfFrame = objc.Send[apple.CGRect](st.surface.native, sel("frame"))
				rootRect, gotRoot = keyboardViewRectInRoot(st, root, "keyboard-root")
			})
			if math.Abs(surfFrame.Origin.X) <= 0.5 &&
				math.Abs(surfFrame.Origin.Y) <= 0.5 &&
				math.Abs(surfFrame.Size.Width-wantW) <= 0.5 &&
				math.Abs(surfFrame.Size.Height-wantH) <= 0.5 &&
				gotRoot &&
				math.Abs(rootRect.Size.Width-wantW) <= 1 &&
				math.Abs(rootRect.Size.Height-wantH) <= 1 {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("%s (%gx%g): surface frame=%+v keyboard-root=%+v (ok=%v)", name, wantW, wantH, surfFrame, rootRect, gotRoot)
	}

	waitSize("iPhone Pro Max Auto Layout", 440, 260)

	proxyRef.SetHeight(252)
	var heightConstant float64
	onMainSync(func() {
		heightConstant = objc.Send[float64](st.heightConstraint, sel("constant"))
		hostHeightConstraint.Send(sel("setConstant:"), 252.0)
		window.Send(selSetNeedsLayout)
		window.Send(sel("layoutIfNeeded"))
	})
	if heightConstant != 252 {
		t.Fatalf("heightConstraint constant = %v, want 252", heightConstant)
	}
	waitSize("after SetHeight(252)", 440, 252)

	onMainSync(func() {
		widthConstraint.Send(sel("setConstant:"), 852.0)
		window.Send(selSetNeedsLayout)
		window.Send(sel("layoutIfNeeded"))
	})
	waitSize("after width constraint update to landscape", 852, 252)
}
