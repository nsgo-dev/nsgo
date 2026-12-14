package core

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestBackgroundDownloadCommandsAndOwner(t *testing.T) {
	var commands []driver.DownloadCommand
	driver.ConnectDownloads(func(command driver.DownloadCommand) error {
		commands = append(commands, command)
		return nil
	})
	defer driver.ConnectDownloads(nil)

	var posted []func()
	root := testRoot(RootOptions{Post: func(fn func()) { posted = append(posted, fn) }})
	defer root.Dispose()
	view := root.Child()
	destination := filepath.Join(t.TempDir(), "film")
	task, err := view.Download(DownloadRequest{URL: "https://localhost/film", Headers: map[string]string{"X-Example": "a"}},
		destination, DownloadOptions{CertificatePEM: "test certificate"})
	if err != nil || task == "" {
		t.Fatalf("start = %q, %v", task, err)
	}
	if start := commands[0]; start.Op != "start" || start.ID != string(task) || start.Path != destination ||
		start.URL != "https://localhost/film" || start.CertificatePEM != "test certificate" || start.Headers["X-Example"] != "a" {
		t.Fatalf("start command = %+v", start)
	}
	var states []DownloadState
	task.OnUpdate(view, func(p DownloadProgress) { states = append(states, p.State) })
	task.Pause()
	task.Resume()
	report := driver.DownloadProgress{ID: string(task), Path: destination, State: "running", Loaded: 1 << 31, Total: 1<<31 + 9}
	driver.ReportDownload(report)
	driver.ReportDownload(report)
	driver.ReportDownload(driver.DownloadProgress{ID: "another", State: "running"})
	if len(states) != 0 {
		t.Fatal("the host ran a view callback directly")
	}
	if len(posted) != 1 {
		t.Fatalf("posted = %d, want 1 (duplicate and unrelated reports must not post)", len(posted))
	}
	for _, fn := range posted {
		fn()
	}
	if !slices.Equal(states, []DownloadState{DownloadRunning}) {
		t.Fatalf("task states = %v", states)
	}
	posted = nil
	view.Dispose()
	driver.ReportDownload(report)
	if len(posted) != 0 {
		t.Fatal("the closed owner still listens")
	}
	task.Cancel()
	task.Forget()

	var ops []string
	for _, c := range commands {
		ops = append(ops, c.Op)
	}
	if want := []string{"start", "list", "pause", "resume", "cancel", "forget"}; !slices.Equal(ops, want) {
		t.Fatalf("commands = %v, want %v", ops, want)
	}
}

func TestBackgroundDownloadRejectsInvalidRequests(t *testing.T) {
	root := testRoot(RootOptions{})
	defer root.Dispose()
	dest := filepath.Join(t.TempDir(), "film")
	cases := []struct {
		req  DownloadRequest
		path string
		opts DownloadOptions
	}{
		{DownloadRequest{URL: "file:///tmp/film"}, dest, DownloadOptions{}},
		{DownloadRequest{URL: "https://name:password@localhost/file"}, dest, DownloadOptions{}},
		{DownloadRequest{URL: "https://localhost/file"}, "relative", DownloadOptions{}},
		{DownloadRequest{URL: "https://localhost/file", Headers: map[string]string{"rAnGe": "bytes=5-"}}, dest, DownloadOptions{}},
		{DownloadRequest{URL: "http://localhost/file"}, dest, DownloadOptions{CertificatePEM: "test certificate"}},
	}
	for i, c := range cases {
		if _, err := root.Download(c.req, c.path, c.opts); err == nil || errors.Is(err, ErrDownloadUnavailable) {
			t.Errorf("invalid request %d = %v", i, err)
		}
	}
	if _, err := root.Download(DownloadRequest{URL: "https://localhost/file"}, dest, DownloadOptions{}); !errors.Is(err, ErrDownloadUnavailable) {
		t.Fatalf("no host = %v", err)
	}
}

func TestBackgroundDownloadTaskRouting32Tasks(t *testing.T) {
	const taskCount = 32
	persisted := make([]driver.DownloadProgress, taskCount)
	for i := range taskCount {
		persisted[i] = driver.DownloadProgress{
			ID:     fmt.Sprintf("task%02d", i),
			Path:   fmt.Sprintf("/downloads/file-%02d.bin", i),
			State:  "running",
			Loaded: int64(i + 1),
			Total:  1000,
		}
	}

	var listCommands int
	driver.ConnectDownloads(func(command driver.DownloadCommand) error {
		if command.Op == "list" {
			listCommands++
			for _, p := range persisted {
				driver.ReportDownload(p)
			}
		}
		return nil
	})
	defer driver.ConnectDownloads(nil)

	var posted []func()
	var postCount int
	root := testRoot(RootOptions{Post: func(fn func()) {
		postCount++
		posted = append(posted, fn)
	}})
	defer root.Dispose()

	drain := func() {
		for len(posted) > 0 {
			batch := posted
			posted = nil
			for _, fn := range batch {
				fn()
			}
		}
	}

	callbacks := make([]int, taskCount)
	lastLoaded := make([]int64, taskCount)
	for i := range taskCount {
		idx := i
		postsBefore := postCount
		DownloadTask(persisted[idx].ID).OnUpdate(root, func(p DownloadProgress) {
			if p.Task != DownloadTask(persisted[idx].ID) {
				t.Errorf("subscriber %d received unrelated task %q", idx, p.Task)
			}
			callbacks[idx]++
			lastLoaded[idx] = p.Loaded
		})
		if got := postCount - postsBefore; got != 1 {
			t.Fatalf("registering task %d caused %d posts, want 1", idx, got)
		}
		drain()
	}

	if listCommands != 1 {
		t.Fatalf("registration list commands = %d, want 1", listCommands)
	}
	if postCount != taskCount {
		t.Fatalf("registration posts = %d, want %d", postCount, taskCount)
	}
	for i := range taskCount {
		if callbacks[i] != 1 || lastLoaded[i] != int64(i+1) {
			t.Fatalf("after registration task %d: callbacks=%d loaded=%d, want 1, %d", i, callbacks[i], lastLoaded[i], i+1)
		}
	}

	// Reset counters and emit one changed progress report per task.
	listCommands = 0
	postCount = 0
	for i := range taskCount {
		callbacks[i] = 0
	}
	for i := range taskCount {
		updated := persisted[i]
		updated.Loaded += 100
		driver.ReportDownload(updated)
	}
	drain()

	if listCommands != 0 {
		t.Fatalf("update list commands = %d, want 0", listCommands)
	}
	if postCount != taskCount {
		t.Fatalf("update posts = %d, want %d", postCount, taskCount)
	}
	for i := range taskCount {
		if callbacks[i] != 1 || lastLoaded[i] != int64(i+101) {
			t.Fatalf("after update task %d: callbacks=%d loaded=%d, want 1, %d", i, callbacks[i], lastLoaded[i], i+101)
		}
	}

	// Duplicate reports must not enqueue any engine posts.
	postCount = 0
	for i := range taskCount {
		updated := persisted[i]
		updated.Loaded += 100
		driver.ReportDownload(updated)
	}
	if postCount != 0 {
		t.Fatalf("duplicate reports caused %d posts, want 0", postCount)
	}
}

func TestBackgroundDownloadGlobalLateAndForgotten(t *testing.T) {
	tasks := map[string]driver.DownloadProgress{
		"running1": {ID: "running1", Path: "/dl/r1", State: "running", Loaded: 10, Total: 100},
		"done1":    {ID: "done1", Path: "/dl/d1", State: "completed", Loaded: 50, Total: 50},
	}
	var listCommands int
	driver.ConnectDownloads(func(command driver.DownloadCommand) error {
		switch command.Op {
		case "list":
			listCommands++
			for _, p := range tasks {
				driver.ReportDownload(p)
			}
		case "forget":
			if p, ok := tasks[command.ID]; ok && (p.State == "completed" || p.State == "failed" || p.State == "canceled" || p.State == "interrupted") {
				delete(tasks, command.ID)
			}
		}
		return nil
	})
	defer driver.ConnectDownloads(nil)

	var posted []func()
	var postCount int
	root := testRoot(RootOptions{Post: func(fn func()) {
		postCount++
		posted = append(posted, fn)
	}})
	defer root.Dispose()
	drain := func() {
		for len(posted) > 0 {
			batch := posted
			posted = nil
			for _, fn := range batch {
				fn()
			}
		}
	}

	// Global listener triggers the single initial list.
	global1 := map[DownloadTask]DownloadProgress{}
	root.OnDownloadUpdate(func(p DownloadProgress) { global1[p.Task] = p })
	drain()
	if listCommands != 1 || postCount != 2 || len(global1) != 2 {
		t.Fatalf("global1 init: lists=%d posts=%d seen=%d, want 1, 2, 2", listCommands, postCount, len(global1))
	}

	// Empty task ID must not act as a global listener.
	var emptyCalled bool
	DownloadTask("").OnUpdate(root, func(DownloadProgress) { emptyCalled = true })
	drain()
	if emptyCalled {
		t.Fatal("empty DownloadTask.OnUpdate received reports")
	}

	// Live task added after initial list is captured for late subscribers.
	postCount = 0
	live := driver.DownloadProgress{ID: "live1", Path: "/dl/l1", State: "running", Loaded: 5, Total: 20}
	tasks[live.ID] = live
	driver.ReportDownload(live)
	drain()
	if postCount != 1 || global1["live1"].Loaded != 5 {
		t.Fatalf("live report: posts=%d global1[live1]=%+v", postCount, global1["live1"])
	}

	// Late per-task subscriber sees only live1, with 0 extra list commands and 0 posts to global1.
	postCount = 0
	var lateTask []DownloadProgress
	DownloadTask("live1").OnUpdate(root, func(p DownloadProgress) { lateTask = append(lateTask, p) })
	drain()
	if listCommands != 1 || postCount != 1 || len(lateTask) != 1 || lateTask[0].Loaded != 5 {
		t.Fatalf("late per-task: lists=%d posts=%d got=%+v", listCommands, postCount, lateTask)
	}

	// Forget terminal task done1, and attempt to forget non-terminal running1.
	DownloadTask("done1").Forget()
	DownloadTask("running1").Forget()

	// Late global subscriber must see running1 and live1, NOT forgotten done1.
	postCount = 0
	global2 := map[DownloadTask]DownloadProgress{}
	root.OnDownloadUpdate(func(p DownloadProgress) { global2[p.Task] = p })
	drain()
	if listCommands != 1 || postCount != 2 {
		t.Fatalf("late global: lists=%d posts=%d, want 1, 2", listCommands, postCount)
	}
	if _, ok := global2["done1"]; ok {
		t.Fatal("late global subscriber received forgotten terminal task done1")
	}
	if global2["running1"].State != DownloadRunning || global2["live1"].State != DownloadRunning {
		t.Fatalf("late global missing active tasks: %+v", global2)
	}

	// Late per-task subscriber for forgotten done1 receives nothing.
	postCount = 0
	var forgottenSeen bool
	DownloadTask("done1").OnUpdate(root, func(DownloadProgress) { forgottenSeen = true })
	drain()
	if postCount != 0 || forgottenSeen {
		t.Fatalf("late per-task for forgotten task: posts=%d seen=%v", postCount, forgottenSeen)
	}

	// Changing live1 notifies global1, global2, and live1's per-task listener (3 posts).
	postCount = 0
	live.Loaded = 15
	driver.ReportDownload(live)
	drain()
	if postCount != 3 || len(lateTask) != 2 || lateTask[1].Loaded != 15 || global1["live1"].Loaded != 15 || global2["live1"].Loaded != 15 {
		t.Fatalf("changed live1: posts=%d lateTask=%+v", postCount, lateTask)
	}
}

func TestBackgroundDownloadDisposalWhilePostsPending(t *testing.T) {
	driver.ConnectDownloads(func(command driver.DownloadCommand) error {
		return nil
	})
	defer driver.ConnectDownloads(nil)

	var posted []func()
	root := testRoot(RootOptions{Post: func(fn func()) { posted = append(posted, fn) }})
	defer root.Dispose()

	// Case 1: owner disposed while posts are already queued.
	child := root.Child()
	var childCalls int
	DownloadTask("t1").OnUpdate(child, func(DownloadProgress) { childCalls++ })
	driver.ReportDownload(driver.DownloadProgress{ID: "t1", State: "running", Loaded: 1, Total: 10})
	driver.ReportDownload(driver.DownloadProgress{ID: "t1", State: "running", Loaded: 2, Total: 10})
	if len(posted) != 2 {
		t.Fatalf("queued posts = %d, want 2", len(posted))
	}
	child.Dispose()
	for _, fn := range posted {
		fn()
	}
	posted = nil
	if childCalls != 0 {
		t.Fatalf("disposed owner ran %d callbacks from pending posts", childCalls)
	}
	driver.ReportDownload(driver.DownloadProgress{ID: "t1", State: "running", Loaded: 3, Total: 10})
	if len(posted) != 0 {
		t.Fatalf("disposed owner received %d new posts", len(posted))
	}

	// Case 2: owner disposed inside callback while a second post is already queued.
	selfDisposing := root.Child()
	var selfCalls []int64
	DownloadTask("t2").OnUpdate(selfDisposing, func(p DownloadProgress) {
		selfCalls = append(selfCalls, p.Loaded)
		selfDisposing.Dispose()
	})
	driver.ReportDownload(driver.DownloadProgress{ID: "t2", State: "running", Loaded: 10, Total: 100})
	driver.ReportDownload(driver.DownloadProgress{ID: "t2", State: "running", Loaded: 20, Total: 100})
	for _, fn := range posted {
		fn()
	}
	posted = nil
	if !slices.Equal(selfCalls, []int64{10}) {
		t.Fatalf("self-disposing callbacks = %v, want [10]", selfCalls)
	}

	// Case 3: Effect re-runs (running cleanups while scope is not disposed) with pending posts from previous run.
	gen := NewSignal(root, 1)
	var effectRuns []string
	root.Effect(func() {
		g := gen.Get()
		DownloadTask("t3").OnUpdate(root, func(p DownloadProgress) {
			effectRuns = append(effectRuns, fmt.Sprintf("gen%d:%d", g, p.Loaded))
		})
	})
	driver.ReportDownload(driver.DownloadProgress{ID: "t3", State: "running", Loaded: 1, Total: 10})
	if len(posted) != 1 {
		t.Fatalf("effect run 1 queued posts = %d, want 1", len(posted))
	}
	// Re-run effect BEFORE draining the pending post from run 1.
	gen.Set(2)
	for _, fn := range posted {
		fn()
	}
	posted = nil
	if !slices.Equal(effectRuns, []string{"gen2:1"}) {
		t.Fatalf("effect re-run callbacks = %v, want [gen2:1]", effectRuns)
	}

	// Case 4: subscribing on an already-disposed scope is a no-op.
	dead := root.Child()
	dead.Dispose()
	var deadCalled bool
	DownloadTask("t3").OnUpdate(dead, func(DownloadProgress) { deadCalled = true })
	if len(posted) != 0 || deadCalled {
		t.Fatalf("already-disposed scope posted=%d called=%v", len(posted), deadCalled)
	}
}

func TestBackgroundDownloadDisposeDuringSyncReplay(t *testing.T) {
	driver.ConnectDownloads(func(command driver.DownloadCommand) error {
		if command.Op == "list" {
			for i := range 8 {
				driver.ReportDownload(driver.DownloadProgress{
					ID:     fmt.Sprintf("sync%d", i),
					State:  "running",
					Loaded: int64(i + 1),
					Total:  100,
				})
			}
		}
		return nil
	})
	defer driver.ConnectDownloads(nil)

	var postCount int
	root := testRoot(RootOptions{Post: func(fn func()) {
		postCount++
		fn()
	}})
	defer root.Dispose()

	// Prime the shared snapshot.
	primer := root.Child()
	primer.OnDownloadUpdate(func(DownloadProgress) {})
	primer.Dispose()

	// Now subscribe with a synchronous Post that disposes on the first replayed item.
	postCount = 0
	view := root.Child()
	var calls int
	view.OnDownloadUpdate(func(DownloadProgress) {
		calls++
		view.Dispose()
	})
	if calls != 1 || postCount != 1 {
		t.Fatalf("sync replay self-dispose: calls=%d posts=%d, want 1, 1", calls, postCount)
	}

	// Further updates must not reach the disposed view.
	postCount = 0
	driver.ReportDownload(driver.DownloadProgress{ID: "sync0", State: "completed", Loaded: 100, Total: 100})
	if calls != 1 || postCount != 0 {
		t.Fatalf("after sync replay dispose: calls=%d posts=%d, want 1, 0", calls, postCount)
	}
}
