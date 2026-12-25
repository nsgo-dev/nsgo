//go:build darwin

package apple

import (
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
)

// taskFixture stands in for UIApplication's background tasks.
var taskFixture struct {
	mu     sync.Mutex
	next   uintptr // the identifier the next task gets
	early  bool    // whether the task expires before UIKit returns its identifier
	expire objc.Block
	ended  []uintptr
}

var taskFixtureClass = sync.OnceValue(func() objc.Class {
	return RegisterClass("NsgoBackgroundTaskFixture", Class("NSObject"), nil, []objc.MethodDef{
		{Cmd: sel("beginBackgroundTaskWithName:expirationHandler:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID, b objc.Block) uintptr {
			taskFixture.expire = b.Copy()
			if taskFixture.early {
				expireTaskFixture()
			}
			return taskFixture.next
		}},
		{Cmd: sel("endBackgroundTask:"), Fn: func(_ objc.ID, _ objc.SEL, task uintptr) {
			taskFixture.mu.Lock()
			defer taskFixture.mu.Unlock()
			taskFixture.ended = append(taskFixture.ended, task)
		}},
	})
})

// expireTaskFixture runs the expiration handler of the fixture's last task, as UIKit does on the main thread.
func expireTaskFixture() { CallBlock(objc.ID(taskFixture.expire)) }

func endedTasks() []uintptr {
	taskFixture.mu.Lock()
	defer taskFixture.mu.Unlock()
	return append([]uintptr(nil), taskFixture.ended...)
}

// useTaskFixture has background tasks begin on the fixture for the rest of the test.
func useTaskFixture(t *testing.T) {
	t.Helper()
	old := backgroundTaskApplication
	app := objc.ID(taskFixtureClass()).Send(sel("new"))
	backgroundTaskApplication = func() objc.ID { return app }
	taskFixture.next, taskFixture.early, taskFixture.ended = 7, false, nil
	t.Cleanup(func() {
		backgroundTaskApplication = old
		if taskFixture.expire != 0 {
			taskFixture.expire.Release()
			taskFixture.expire = 0
		}
		app.Send(selRelease)
	})
}

func wantEnded(t *testing.T, when string, want int) {
	t.Helper()
	ended := endedTasks()
	if len(ended) != want {
		t.Fatalf("%s: UIKit's task ended %d times, want %d", when, len(ended), want)
	}
	for _, id := range ended {
		if id != 7 {
			t.Fatalf("%s: ended task %d, want 7", when, id)
		}
	}
}

func TestBackgroundTaskReleasedEarlyEndsOnce(t *testing.T) {
	useTaskFixture(t)
	WithPool(func() {
		expired := 0
		task := BeginBackgroundTask("release", func() { expired++ })
		wantEnded(t, "while held", 0)
		task.End()
		task.End()
		wantEnded(t, "once released", 1)
		expireTaskFixture()
		wantEnded(t, "expired after the release", 1)
		if expired != 0 {
			t.Error("expired ran for a task already released")
		}
	})
}

func TestBackgroundTaskExpiryEndsOnceAfterItsGrace(t *testing.T) {
	useTaskFixture(t)
	WithPool(func() {
		expired := 0
		task := BeginBackgroundTask("expire", func() { expired++ })
		expireTaskFixture()
		expireTaskFixture()
		if expired != 1 {
			t.Fatalf("expired ran %d times, want once", expired)
		}
		wantEnded(t, "within the grace", 0)
		deadline := time.Now().Add(10 * time.Second)
		for len(endedTasks()) == 0 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		wantEnded(t, "after the grace", 1)
		task.End()
		wantEnded(t, "released after it expired", 1)
	})
}

func TestBackgroundTaskExpiryWithoutAHandlerEndsAtOnce(t *testing.T) {
	useTaskFixture(t)
	WithPool(func() {
		task := BeginBackgroundTask("expire", nil)
		expireTaskFixture()
		wantEnded(t, "expired", 1)
		task.End()
		wantEnded(t, "released after it expired", 1)
	})
}

func TestBackgroundTaskExpiringAsItBeginsEndsOnce(t *testing.T) {
	useTaskFixture(t)
	taskFixture.early = true
	WithPool(func() {
		task := BeginBackgroundTask("early", nil)
		wantEnded(t, "begun", 1)
		task.End()
		wantEnded(t, "released", 1)
	})
}

func TestBackgroundTaskRefused(t *testing.T) {
	useTaskFixture(t)
	// Without UIKit the fixture's invalid identifier is 0.
	taskFixture.next = uintptr(Global(uikitPath, "UIBackgroundTaskInvalid"))
	WithPool(func() {
		task := BeginBackgroundTask("refused", nil)
		if task != nil {
			t.Fatal("a refused task was returned")
		}
		task.End()
	})
	wantEnded(t, "refused", 0)
}
