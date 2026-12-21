//go:build ios && nsgotest

package ios

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// The real Foundation coordinator reads this app's own file. Mutating or
// removing its source after import must not invalidate the delivered path.
func TestOpenedDocumentIsAnIndependentCoordinatedCopy(t *testing.T) {
	name := "a #日本 document.nsgo"
	source := filepath.Join(t.TempDir(), name)
	const body = "NSGo imported document\n"
	if err := os.WriteFile(source, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	var url objc.ID
	onMainSync(func() {
		url = ffi.GetID(ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(source)), sel("retain"))
	})
	defer onMainSync(func() { ffi.Send(url, selRelease) })
	path, err := importOpenedFile(url)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(filepath.Dir(path))
	if path == source || filepath.Base(path) != name || !filepath.IsAbs(path) {
		t.Fatalf("imported path = %q, source = %q", path, source)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != body {
		t.Fatalf("imported bytes = %q, %v", got, err)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("imported file permissions = %v, %v", info, err)
	}
}

func TestOpenedDocumentsRefuseDirectoriesAndMissingFiles(t *testing.T) {
	for _, source := range []string{t.TempDir(), filepath.Join(t.TempDir(), "missing.nsgo")} {
		var url objc.ID
		onMainSync(func() {
			url = ffi.GetID(ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(source)), sel("retain"))
		})
		path, err := importOpenedFile(url)
		onMainSync(func() { ffi.Send(url, selRelease) })
		if err == nil || path != "" {
			t.Fatalf("invalid document %q returned %q, %v", source, path, err)
		}
	}
}

// Use ordinary test objects exposing URL/URLContexts, rather than trying
// to construct UIKit-owned UIOpenURLContexts. This exercises the registered
// scene delegate and connection-options paths without a system picker.
var fileTestURLs = map[objc.ID]objc.ID{}
var fileTestContexts = map[objc.ID]objc.ID{}
var fileTestContextClass, fileTestOptionsClass objc.Class

var (
	docSendMu       sync.Mutex
	docSendClass    objc.Class
	docSendChannels = map[objc.ID]chan string{}
)

func fileContextsForTest(urls []objc.ID) (contexts objc.ID, release func()) {
	if fileTestContextClass == 0 {
		fileTestContextClass = register("NsgoFileOpenContextForTest", apple.Class("NSObject"), nil,
			[]objc.MethodDef{{Cmd: sel("URL"), Fn: func(self objc.ID, _ objc.SEL) objc.ID { return fileTestURLs[self] }}})
		fileTestOptionsClass = register("NsgoFileOpenOptionsForTest", apple.Class("NSObject"), nil,
			[]objc.MethodDef{{Cmd: sel("URLContexts"), Fn: func(self objc.ID, _ objc.SEL) objc.ID { return fileTestContexts[self] }}})
	}
	contexts = ffi.GetID(objc.ID(apple.Class("NSMutableSet")), selNew)
	var objects []objc.ID
	for _, url := range urls {
		c := ffi.GetID(objc.ID(fileTestContextClass), selNew)
		fileTestURLs[c] = ffi.GetID(url, sel("retain"))
		objects = append(objects, c)
		ffi.SendID(contexts, sel("addObject:"), c)
	}
	return contexts, func() {
		for _, c := range objects {
			ffi.Send(fileTestURLs[c], selRelease)
			delete(fileTestURLs, c)
			ffi.Send(c, selRelease)
		}
		ffi.Send(contexts, selRelease)
	}
}

func waitForFileImport(t *testing.T) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(time.Millisecond) {
		fileOpens.Lock()
		running := fileOpens.running
		fileOpens.Unlock()
		if !running {
			// The worker posted delivery before reporting itself idle.
			onMainSync(func() {})
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the native document import did not complete")
		}
	}
}

func TestSceneOpenedDocumentsStaySeparateFromLinks(t *testing.T) {
	source := filepath.Join(t.TempDir(), "warm #日本.nsgo")
	if err := os.WriteFile(source, []byte("warm native document"), 0600); err != nil {
		t.Fatal(err)
	}
	files := make(chan []string, 1)
	links := make(chan []string, 1)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.OnOpenFiles(func(paths []string) { files <- paths })
		cx.OnOpenLinks(func(urls []string) { links <- urls })
		return core.Text{Content: "Document delegate test"}
	})
	app.WaitFor("text:Document delegate test", 5*time.Second)
	onMainSync(func() {
		file := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(source))
		link := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("URLWithString:"), apple.NSString("nsgo-test://documents"))
		contexts, release := fileContextsForTest([]objc.ID{file, link})
		defer release()
		scene := ffi.GetID(runner.window, sel("windowScene"))
		ffi.SendIDID(ffi.GetID(scene, sel("delegate")), sel("scene:openURLContexts:"), scene, contexts)
	})
	select {
	case paths := <-files:
		if len(paths) != 1 || filepath.Base(paths[0]) != filepath.Base(source) || paths[0] == source {
			t.Fatalf("native file event = %v", paths)
		}
		defer os.RemoveAll(filepath.Dir(paths[0]))
		if err := os.Remove(source); err != nil {
			t.Fatal(err)
		}
		if data, err := os.ReadFile(paths[0]); err != nil || string(data) != "warm native document" {
			t.Fatalf("native imported contents = %q, %v", data, err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the scene delegate did not deliver the file")
	}
	select {
	case urls := <-links:
		if len(urls) != 1 || urls[0] != "nsgo-test://documents" {
			t.Fatalf("native link event = %v", urls)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the scene delegate dropped the custom link")
	}
}

func TestSceneConnectionDocumentsWaitForTheFirstHandler(t *testing.T) {
	source := filepath.Join(t.TempDir(), "launch.nsgo")
	if err := os.WriteFile(source, []byte("launch native document"), 0600); err != nil {
		t.Fatal(err)
	}
	ready := make(chan *core.Scope, 1)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		ready <- cx
		return core.Text{Content: "Waiting for a document handler"}
	})
	app.WaitFor("text:Waiting for a document handler", 5*time.Second)
	cx := <-ready
	onMainSync(func() {
		url := ffi.GetIDOfID(objc.ID(apple.Class("NSURL")), sel("fileURLWithPath:"), apple.NSString(source))
		contexts, release := fileContextsForTest([]objc.ID{url})
		defer release()
		options := ffi.GetID(objc.ID(fileTestOptionsClass), selNew)
		defer ffi.Send(options, selRelease)
		fileTestContexts[options] = contexts
		defer delete(fileTestContexts, options)
		takeConnectionLinks(options)
	})
	waitForFileImport(t)
	files := make(chan []string, 1)
	cx.Post(func() { cx.OnOpenFiles(func(paths []string) { files <- paths }) })
	select {
	case paths := <-files:
		if len(paths) != 1 || filepath.Base(paths[0]) != "launch.nsgo" {
			t.Fatalf("queued connection documents = %v", paths)
		}
		defer os.RemoveAll(filepath.Dir(paths[0]))
		if data, err := os.ReadFile(paths[0]); err != nil || string(data) != "launch native document" {
			t.Fatalf("queued import = %q, %v", data, err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the first handler did not receive the connection's document")
	}
}

// TestSystemDocumentOpenInRoutesToRegisteredApp needs the owned
// testdata/iosdocuments app installed by the packaging integration test.
// It presents Open In, then invokes UIKit's default-recipient action to
// perform a real system transfer without tapping an out-of-process picker.
// Its auxiliary link case uses UIApplication through the public core API.
// waitOpenInSheet waits up to 15 seconds for the Open In sheet over the test window to be fully presented (shown), or to be gone with the app active and its window key (not shown).
func waitOpenInSheet(t *testing.T, shown bool) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		done := false
		onMainSync(func() {
			var sheet objc.ID
			if root := ffi.GetID(runner.window, sel("rootViewController")); root != 0 {
				sheet = ffi.GetID(root, sel("presentedViewController"))
			}
			if shown {
				done = sheet != 0 && !ffi.GetBool(sheet, sel("isBeingPresented"))
				return
			}
			application := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
			done = sheet == 0 && ffi.GetInt(application, sel("applicationState")) == 0 && ffi.GetBool(runner.window, sel("isKeyWindow"))
		})
		if done {
			return
		}
		if time.Now().After(deadline) {
			if shown {
				t.Fatal("the Open In sheet did not finish presenting")
			}
			t.Fatal("the Open In sheet did not go away, leaving the app active")
		}
	}
}

func TestSystemDocumentOpenInRoutesToRegisteredApp(t *testing.T) {
	which := os.Getenv("NSGO_IOS_DOCUMENT_CASE")
	if which != "cold" && which != "warm" && which != "link" {
		t.Skip("needs the owned iOS document receiver and NSGO_IOS_DOCUMENT_CASE=cold, warm or link")
	}
	ready := make(chan *core.Scope, 1)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		ready <- cx
		return core.Text{Content: "Send a system document"}
	})
	app.WaitFor("text:Send a system document", 5*time.Second)
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		active := false
		onMainSync(func() {
			application := ffi.GetID(objc.ID(apple.Class("UIApplication")), sel("sharedApplication"))
			active = ffi.GetInt(application, sel("applicationState")) == 0 && ffi.GetBool(runner.window, sel("isKeyWindow"))
		})
		if active {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the document sender did not become active")
		}
	}
	cx := <-ready
	if which == "link" {
		opened := make(chan bool, 1)
		cx.Post(func() {
			cx.OpenURL("nsgo1385documents://separate-link", func(ok bool) { opened <- ok })
		})
		select {
		case ok := <-opened:
			if !ok {
				t.Fatal("UIKit did not open the receiver's custom link")
			}
		case <-time.After(30 * time.Second):
			t.Fatal("UIKit did not answer the custom-link request")
		}
		return
	}
	name := which + " #日本.nsgo1385doc"
	source := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(source, []byte("NSGo system document "+which+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	shown := make(chan error, 1)
	cx.Post(func() {
		cx.OpenFile(core.SharedFile{Path: source}, func(opened bool, err error) {
			if err == nil && !opened {
				err = fmt.Errorf("UIKit has no app for the registered document")
			}
			shown <- err
		})
	})
	select {
	case err := <-shown:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("UIKit did not present Open In")
	}
	sent := make(chan string, 1)
	action := sel("openDocumentWithDefaultApplication")
	var (
		controller  objc.ID
		delegate    objc.ID
		unavailable bool
	)
	// cx.OpenFile reports the Open In sheet once UIKit starts presenting it, which takes about a second more on a hosted runner. Dismissing it before then missed it: the sheet showed after the dismissal, stayed over this app, and the handoff below never reached the receiver (#4765).
	waitOpenInSheet(t, true)
	onMainSync(func() {
		controller = runner.opening
		if controller == 0 {
			return
		}
		t.Logf("native document UTI: %s", apple.GoString(ffi.GetID(controller, sel("UTI"))))
		// Dismiss the Open In modal sheet before handing off to Launch Services.
		ffi.SendBool(controller, sel("dismissMenuAnimated:"), false)
		if !ffi.GetBoolOfSel(controller, sel("respondsToSelector:"), action) {
			unavailable = true
			return
		}
		if docSendClass == 0 {
			docSendClass = register("NsgoDocumentSendingForTest", apple.Class("NSObject"), nil, []objc.MethodDef{{
				Cmd: sel("documentInteractionController:didEndSendingToApplication:"),
				Fn: func(self objc.ID, _ objc.SEL, _, application objc.ID) {
					docSendMu.Lock()
					ch := docSendChannels[self]
					docSendMu.Unlock()
					if ch == nil {
						return
					}
					select {
					case ch <- apple.GoString(application):
					default:
					}
				},
			}})
		}
		delegate = ffi.GetID(objc.ID(docSendClass), selNew)
		docSendMu.Lock()
		docSendChannels[delegate] = sent
		docSendMu.Unlock()
		ffi.Send(controller, sel("retain"))
		ffi.SendID(controller, sel("setDelegate:"), delegate)
	})
	if controller == 0 {
		t.Fatal("UIKit did not retain the document interaction controller")
	}
	if unavailable {
		t.Fatal("UIKit's native document handoff action is unavailable")
	}
	// Hand off only once the sheet is gone and this app is active again with its window key.
	waitOpenInSheet(t, false)
	// The test host already uses private UIKit input helpers. Keep this
	// selector test-only too: UIKit performs the transfer and creates the
	// receiver's real UIOpenURLContext; no delegate event is fabricated.
	//
	// Run openDocumentWithDefaultApplication off the main thread: UIKit's
	// helper calls -[NSOperation start] synchronously on the caller's thread
	// for LSApplicationWorkspace's open-resource operation, which performs a
	// synchronous XPC call to lsd. Running it inside onMainSync blocks the
	// UIKit main run loop while FrontBoard transitions scenes and while lsd's
	// completion callback dispatches back to the main queue, causing deadlocks
	// on slower runners (#4397).
	// Handing the document over brings the receiver to the front and sends this app to the background, where iOS suspends it within seconds unless it holds a background task. On a slow simulator the handoff outlasts that, the suspended test never returns and the run ends with no exit code (#4397), so the wait runs in one, as an app finishing work after it leaves the screen would.
	withBackgroundTask("nsgo document handoff test", func() {
		openDone := make(chan struct{})
		go func() {
			defer close(openDone)
			apple.WithPool(func() {
				ffi.Send(controller, action)
			})
		}()
		var (
			application string
			gotSent     bool
			returned    bool
		)
		defer func() {
			if !returned {
				return
			}
			onMainSync(func() {
				ffi.SendID(controller, sel("setDelegate:"), objc.ID(0))
				docSendMu.Lock()
				delete(docSendChannels, delegate)
				docSendMu.Unlock()
				ffi.Send(delegate, selRelease)
				ffi.Send(controller, selRelease)
			})
		}()
		// The receiver's cold launch is the slow part, and its time follows the host's load, not this code: on a freshly booted 3-core hosted runner, whose load stays in the hundreds for its first half hour, RunningBoard took 52s, 70s and more than 100s to launch the receiver after lsd issued the open, and under a second once the load fell (#4765). Three minutes covers that; a handoff that never completes still fails here.
		timer := time.NewTimer(3 * time.Minute)
		defer timer.Stop()
		for !gotSent || !returned {
			select {
			case appID := <-sent:
				application = appID
				gotSent = true
				sent = nil
			case <-openDone:
				returned = true
				openDone = nil
			case <-timer.C:
				switch {
				case !returned && !gotSent:
					t.Fatal("UIKit's openDocumentWithDefaultApplication did not finish")
				case !gotSent:
					t.Fatal("UIKit did not finish sending the file")
				default:
					t.Fatalf("UIKit sent the file to %q, but openDocumentWithDefaultApplication did not return", application)
				}
			}
		}
		if application != "dev.nsgo.documents1385" {
			t.Fatalf("UIKit sent the file to %q", application)
		}
		t.Logf("UIKit completed sending %s to %s", name, application)
	})
}
