//go:build ios && nsgotest

package ios

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// SceneReconnectForTest disconnects the app's scene and connects it again through the scene delegate's methods, as UIKit does with a scene it releases in the background and brings back as the user returns. It reports whether the surface kept its engine and whether its view shows in a new key window of the scene.
func SceneReconnectForTest() (kept, shown bool) {
	onMainSync(func() {
		old, e := ffi.GetID(runner.window, sel("retain")), runner.engine
		defer ffi.Send(old, selRelease)
		scene := ffi.GetID(old, sel("windowScene"))
		delegate := ffi.GetID(scene, sel("delegate"))
		if ffi.GetBoolOfSel(delegate, sel("respondsToSelector:"), sel("sceneDidDisconnect:")) {
			ffi.SendID(delegate, sel("sceneDidDisconnect:"), scene)
		}
		ffi.SendIDIDID(delegate, sel("scene:willConnectToSession:options:"), scene, ffi.GetID(scene, sel("session")), objc.ID(0))
		kept = runner.engine == e
		shown = runner.window != 0 && runner.window != old && runner.uiWindow() == runner.window && ffi.GetBool(runner.window, sel("isKeyWindow"))
	})
	return kept, shown
}

// SystemGestureEdgesForTest asks UIKit's root controller for its preference.
func SystemGestureEdgesForTest() uint {
	var edges uint
	onMainSync(func() {
		edges = ffi.GetUint(runner.controller, sel("preferredScreenEdgesDeferringSystemGestures"))
	})
	return edges
}

// SceneForTest is one of the scenes UIKit connected the app's, as UIKit and the engine have it.
type SceneForTest struct {
	// Scene is the UIWindowScene, Window its key window and View the view its root view controller shows, 0 for none.
	Scene, Window, View objc.ID
	// Surface says the view is a surface of the app's, Tree is the engine's ID of the tree it shows, 0 for the first, and Attached whether an engine runs that tree.
	Surface, Attached bool
	Tree              uint32
	// StatusBar and Orientations are what the root view controller answers UIKit: its UIStatusBarStyle and its UIInterfaceOrientationMask.
	StatusBar    int
	Orientations uint
	// Foreground says the scene is in the foreground, active or not.
	Foreground bool
}

// DetachHardwareKeyboardForTest tells the system no hardware keyboard is connected, as a newly booted simulator has none, so that a focused field shows the software keyboard. The keys a test presses on a simulator are IOHID keyboard events, and once UIKit takes one it counts a hardware keyboard as connected for as long as the simulator runs, in every app launched after it too, so focus shows no software keyboard and leaves the inset at 0. On a physical device it does nothing: a real keyboard is the user's.
func DetachHardwareKeyboardForTest() error {
	if !runningOnSimulator() {
		return nil
	}
	gs, err := purego.Dlopen("/System/Library/PrivateFrameworks/GraphicsServices.framework/GraphicsServices", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return err
	}
	sym, err := purego.Dlsym(gs, "GSEventSetHardwareKeyboardAttached")
	if err != nil {
		return err
	}
	var setAttached func(attached bool, layout uint32)
	purego.RegisterFunc(&setAttached, sym)
	onMainSync(func() { setAttached(false, 0) })
	return nil
}

// MultipleScenesForTest reports whether UIKit can show the app in several scenes at once: an iPad's, when the app declares them.
func MultipleScenesForTest() bool {
	var ok bool
	onMainSync(func() {
		const pad = 1
		ok = multipleScenes() && ffi.GetInt(ffi.GetID(objc.ID(apple.Class("UIDevice")), sel("currentDevice")), sel("userInterfaceIdiom")) == pad
	})
	return ok
}

// ScenesForTest returns the scenes UIKit connected, the one with the engine's first tree first and the rest by their trees.
func ScenesForTest() []SceneForTest {
	var out []SceneForTest
	onMainSync(func() {
		app := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
		apple.ForEach(ffi.GetID(app, sel("connectedScenes")), func(scene objc.ID) { out = append(out, sceneState(scene)) })
	})
	slices.SortFunc(out, func(a, b SceneForTest) int {
		if a.Surface != b.Surface {
			if a.Surface {
				return -1
			}
			return 1
		}
		return int(a.Tree) - int(b.Tree)
	})
	return out
}

// Refresh returns sc as UIKit and the engine have it now.
func (sc SceneForTest) Refresh() SceneForTest {
	var out SceneForTest
	onMainSync(func() { out = sceneState(sc.Scene) })
	return out
}

func sceneState(scene objc.ID) SceneForTest {
	sc := SceneForTest{Scene: scene}
	state := ffi.GetInt(scene, sel("activationState"))
	sc.Foreground = state == 0 || state == 1
	apple.ForEach(ffi.GetID(scene, sel("windows")), func(w objc.ID) {
		if ffi.GetBool(w, sel("isKeyWindow")) || sc.Window == 0 && !ffi.GetBool(w, sel("isHidden")) {
			sc.Window = w
		}
	})
	if sc.Window == 0 {
		return sc
	}
	ctrl := ffi.GetID(sc.Window, sel("rootViewController"))
	if ctrl == 0 {
		return sc
	}
	sc.View = ffi.GetID(ctrl, sel("viewIfLoaded"))
	sc.StatusBar = ffi.GetInt(ctrl, sel("preferredStatusBarStyle"))
	sc.Orientations = ffi.GetUint(ctrl, sel("supportedInterfaceOrientations"))
	v := views[sc.View]
	if v == nil || v.surface.native != sc.View {
		return sc
	}
	s := v.surface
	sc.Surface, sc.Tree, sc.Attached = true, s.tree, s.engine != nil
	return sc
}

// waitScenes waits up to wait for done to hold of the connected scenes.
func waitScenes(wait time.Duration, what string, done func([]SceneForTest) bool) error {
	deadline := time.Now().Add(wait)
	for {
		if done(ScenesForTest()) {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s within %v: %+v", what, wait, ScenesForTest())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// requestScene asks UIKit to activate session, a new one when it is 0, as the user opening a window of the app, or bringing one to the front, does.
func requestScene(session objc.ID) error {
	failed := make(chan string, 1)
	onMainSync(func() {
		handler := objcblock.New(func(_ objc.Block, err objc.ID) {
			failed <- apple.GoString(ffi.GetID(err, sel("localizedDescription")))
		})
		app := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
		ffi.SendIDIDIDBlock(app, sel("requestSceneSessionActivation:userActivity:options:errorHandler:"), session, objc.ID(0), objc.ID(0), handler)
		ffi.BlockRelease(handler)
	})
	select {
	case msg := <-failed:
		return errors.New(msg)
	case <-time.After(300 * time.Millisecond):
		return nil
	}
}

// OpenSceneForTest asks UIKit for a new scene session, as the user opening another window of the app does, and waits up to wait for it to show a tree of its own, attached to the engine, in the foreground. It returns that scene.
func OpenSceneForTest(wait time.Duration) (SceneForTest, error) {
	before := ScenesForTest()
	if err := requestScene(0); err != nil {
		return SceneForTest{}, err
	}
	var opened SceneForTest
	err := waitScenes(wait, "no new scene showed a tree", func(scs []SceneForTest) bool {
		for _, sc := range scs {
			if !slices.ContainsFunc(before, func(b SceneForTest) bool { return b.Scene == sc.Scene }) && sc.Attached && sc.Foreground {
				opened = sc
				return true
			}
		}
		return false
	})
	return opened, err
}

// ActivateSceneForTest brings sc to the front and waits up to wait for it to be active.
func ActivateSceneForTest(sc SceneForTest, wait time.Duration) error {
	var session objc.ID
	onMainSync(func() { session = ffi.GetID(sc.Scene, sel("session")) })
	if err := requestScene(session); err != nil {
		return err
	}
	return waitScenes(wait, "the scene did not come to the front", func([]SceneForTest) bool {
		var active bool
		onMainSync(func() { active = ffi.GetInt(sc.Scene, sel("activationState")) == 0 })
		return active
	})
}

// CloseSceneForTest asks UIKit to destroy sc's session, as the user closing one of the app's windows does, brings keep to the front, and waits up to wait for UIKit to disconnect sc, the backend to let its surface go and keep to be active.
//
// Closing one of two side-by-side scenes can send the entire app to the background. Wake the test on UIKit's disconnect notification so it can request the kept scene without waiting for the next 50 ms poll or for surface teardown (#4765).
func CloseSceneForTest(sc, keep SceneForTest, wait time.Duration) error {
	var surface *surface
	var session objc.ID
	var stop func()
	disconnected := make(chan error, 1)
	finish := func(err error) {
		select {
		case disconnected <- err:
		default:
		}
	}
	onMainSync(func() {
		if v := views[sc.View]; v != nil {
			surface = v.surface
		}
		session = ffi.GetID(keep.Scene, sel("session"))
		center := ffi.GetID(objc.ID(apple.Class("NSNotificationCenter")), sel("defaultCenter"))
		stop = apple.Observe(center, apple.Global(uikitPath, "UISceneDidDisconnectNotification"), func(note objc.ID) {
			if ffi.GetID(note, sel("object")) == sc.Scene {
				finish(nil)
			}
		})
		app := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
		handler := objcblock.New(func(_ objc.Block, err objc.ID) {
			finish(fmt.Errorf("closing a scene failed: %s", apple.GoString(ffi.GetID(err, sel("localizedDescription")))))
		})
		ffi.SendIDIDBlock(app, sel("requestSceneSessionDestruction:options:errorHandler:"), ffi.GetID(sc.Scene, sel("session")), objc.ID(0), handler)
		ffi.BlockRelease(handler)
	})
	defer onMainSync(stop)
	select {
	case err := <-disconnected:
		if err != nil {
			return err
		}
	case <-time.After(wait):
		return fmt.Errorf("the scene did not disconnect within %v", wait)
	}
	if err := requestScene(session); err != nil {
		return err
	}
	if err := waitScenes(wait, "the scene stayed", func(scs []SceneForTest) bool {
		return !slices.ContainsFunc(scs, func(o SceneForTest) bool { return o.Scene == sc.Scene })
	}); err != nil {
		return err
	}
	if err := waitScenes(wait, "the closed scene's surface stayed", func([]SceneForTest) bool {
		var gone bool
		onMainSync(func() { gone = surface == nil || surface == runner || !slices.Contains(scenes, surface) })
		return gone
	}); err != nil {
		return err
	}
	return waitScenes(wait, "the kept scene did not come to the front", func([]SceneForTest) bool {
		var active bool
		onMainSync(func() { active = ffi.GetInt(keep.Scene, sel("activationState")) == 0 })
		return active
	})
}

// CloseOtherScenesForTest closes every scene but the one the engine's first tree shows, keeping that one in front, as a test leaves the app for the next, which iPadOS would otherwise connect the sessions of again.
func CloseOtherScenesForTest(wait time.Duration) error {
	first := runnerScene()
	var keep SceneForTest
	for _, sc := range ScenesForTest() {
		if sc.Scene == first {
			keep = sc
		}
	}
	for _, sc := range ScenesForTest() {
		if sc.Scene == first {
			continue
		}
		if err := CloseSceneForTest(sc, keep, wait); err != nil {
			return err
		}
	}
	return nil
}

// runnerScene is the scene the engine's first tree shows in, 0 while in none.
func runnerScene() objc.ID {
	var scene objc.ID
	onMainSync(func() {
		if runner.window != 0 {
			scene = ffi.GetID(runner.window, sel("windowScene"))
		}
	})
	return scene
}

// DisconnectSceneForTest calls the scene delegate's sceneDidDisconnect: for sc, as UIKit does as it releases a scene in the background, and returns what connects it again through scene:willConnectToSession:options:, as UIKit does as the user returns to it.
func DisconnectSceneForTest(sc SceneForTest) (reconnect func()) {
	onMainSync(func() { ffi.SendID(ffi.GetID(sc.Scene, sel("delegate")), sel("sceneDidDisconnect:"), sc.Scene) })
	return func() {
		onMainSync(func() {
			ffi.SendIDIDID(ffi.GetID(sc.Scene, sel("delegate")), sel("scene:willConnectToSession:options:"), sc.Scene, ffi.GetID(sc.Scene, sel("session")), objc.ID(0))
		})
	}
}

// DiscardSceneSessionForTest tells the app the system discarded sc's session while its scene stays connected, as iPadOS does with the session it restores for an app the user killed.
func DiscardSceneSessionForTest(sc SceneForTest) {
	onMainSync(func() {
		sessions := ffi.GetID(objc.ID(apple.Class("NSMutableSet")), selNew)
		ffi.SendID(sessions, sel("addObject:"), ffi.GetID(sc.Scene, sel("session")))
		app := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
		ffi.SendIDID(ffi.GetID(app, sel("delegate")), sel("application:didDiscardSceneSessions:"), app, sessions)
		ffi.Send(sessions, selRelease)
	})
}

// PressInSceneForTest presses the middle of the view with testID in the tree sc shows, through sc's window.
func PressInSceneForTest(sc SceneForTest, testID string) error {
	var s *surface
	var at driver.Point
	var err error
	onMainSync(func() {
		v := views[sc.View]
		if v == nil {
			err = errors.New("the scene shows no surface")
			return
		}
		s = v.surface
		i := slices.IndexFunc(s.views, func(v *view) bool { return v != nil && v.viewProps().TestID == testID })
		if i < 0 {
			err = fmt.Errorf("the scene shows no %q", testID)
			return
		}
		n := s.views[i].native
		b := ffi.GetRect(n, selBounds)
		p := ffi.GetPointOfPointID(n, sel("convertPoint:toView:"), apple.CGPoint{X: b.Size.Width / 2, Y: b.Size.Height / 2}, objc.ID(0))
		at = driver.Point{X: driver.Points(p.X), Y: driver.Points(p.Y)}
	})
	if err != nil {
		return err
	}
	return (&testSurface{s: s}).Press(at, 0, driver.Modifiers{})
}
