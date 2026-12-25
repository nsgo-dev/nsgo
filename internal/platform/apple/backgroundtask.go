//go:build darwin

package apple

import (
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// backgroundTaskGrace is how long after its expiration handler a background task may stay open, for what the app does about it. UIKit warns about four seconds before the time ends (iOS 27.3's simulator), and iOS kills an app that keeps a task past the end.
const backgroundTaskGrace = time.Second

// backgroundTaskApplication returns UIKit's application, 0 without one, as in an app extension; a variable so tests stand in for it.
var backgroundTaskApplication = func() objc.ID {
	c := Class("UIApplication")
	if c == 0 {
		return 0
	}
	return objc.ID(c).Send(sel("sharedApplication"))
}

// BackgroundTask is time UIKit grants the app to keep running in the background, which ends once, by End or a while after the system takes it back.
type BackgroundTask struct {
	mu    sync.Mutex
	app   objc.ID
	id    uintptr
	begun bool
	ended bool
	grace *time.Timer
}

// BeginBackgroundTask asks UIKit for time in the background under name, on the main thread, and returns nil when it grants none. When the system takes the time back, expired runs on the main thread and the task ends by itself within backgroundTaskGrace, or at once for a nil expired.
func BeginBackgroundTask(name string, expired func()) *BackgroundTask {
	app := backgroundTaskApplication()
	if app == 0 || !responds(app, "beginBackgroundTaskWithName:expirationHandler:") {
		return nil
	}
	t := &BackgroundTask{app: app}
	handler := objcblock.New(func(objc.Block) { t.expire(expired) })
	id := objc.Send[uintptr](app, sel("beginBackgroundTaskWithName:expirationHandler:"), NSString(name), handler)
	handler.Release()
	if id == uintptr(Global(uikitPath, "UIBackgroundTaskInvalid")) {
		return nil
	}
	t.mu.Lock()
	t.id, t.begun = id, true
	ended := t.ended
	t.mu.Unlock()
	if ended {
		// It expired before UIKit returned its identifier.
		app.Send(sel("endBackgroundTask:"), id)
	}
	return t
}

func (t *BackgroundTask) expire(expired func()) {
	if expired == nil {
		t.End()
		return
	}
	t.mu.Lock()
	if t.ended || t.grace != nil {
		t.mu.Unlock()
		return
	}
	t.grace = time.AfterFunc(backgroundTaskGrace, t.End)
	t.mu.Unlock()
	expired()
}

// End gives the time back, on any thread. A nil task and one that ended do nothing.
func (t *BackgroundTask) End() {
	if t == nil {
		return
	}
	t.mu.Lock()
	if t.ended {
		t.mu.Unlock()
		return
	}
	t.ended = true
	if t.grace != nil {
		t.grace.Stop()
	}
	id, begun := t.id, t.begun
	t.mu.Unlock()
	if begun {
		t.app.Send(sel("endBackgroundTask:"), id)
	}
}
