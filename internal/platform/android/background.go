package android

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
)

// backgroundRefreshEnv is set to "1" by the runtime that starts the app where its manifest declares BackgroundRefreshService (background.refresh in nsgo.yaml), also for a process the service starts without a view.
const backgroundRefreshEnv = "NSGO_BACKGROUND_REFRESH"

// backgroundCommand is what Go sends BackgroundRefreshService as extBackgroundRefresh's JSON: a schedule or its cancel, a notification to show without a view, or the end of a run.
type backgroundCommand struct {
	Op string `json:"op"`
	// Interval is a schedule's period in milliseconds.
	Interval int64 `json:"interval,omitempty"`
	// Run names the run a done ends, and OK says whether its handler succeeded.
	Run int64 `json:"run,omitempty"`
	OK  bool  `json:"ok,omitempty"`
	// Seq names a notify, which the runtime's notified answers.
	Seq uint64 `json:"seq,omitempty"`
	// A notify's notification, as ItemShowNotification carries it: At in Unix milliseconds, 0 for now.
	ID      string `json:"id,omitempty"`
	Title   string `json:"title,omitempty"`
	Body    string `json:"body,omitempty"`
	Silent  bool   `json:"silent,omitempty"`
	At      int64  `json:"at,omitempty"`
	Repeat  int    `json:"repeat,omitempty"`
	Actions string `json:"actions,omitempty"`
	Sound   string `json:"sound,omitempty"`
}

// backgroundReport is what BackgroundRefreshService sends Go as msgBackgroundRefresh's JSON: a run to start or stop, or a notify's answer.
type backgroundReport struct {
	Op    string `json:"op"`
	Run   int64  `json:"run"`
	Seq   uint64 `json:"seq"`
	Shown bool   `json:"shown"`
}

// backgroundRefresh is the Android host of core's background refresh, over the runtime's pipe.
type backgroundRefresh struct {
	send func([]byte) error

	mu      sync.Mutex
	seq     uint64
	answers map[uint64]chan bool
	runs    map[int64]context.CancelFunc
}

func newBackgroundRefresh(send func([]byte) error) *backgroundRefresh {
	return &backgroundRefresh{send: send, answers: map[uint64]chan bool{}, runs: map[int64]context.CancelFunc{}}
}

// host is b as core reaches it.
func (b *backgroundRefresh) host() *driver.BackgroundRefreshHost {
	return &driver.BackgroundRefreshHost{
		Schedule: func(every time.Duration) error {
			return b.command(backgroundCommand{Op: "schedule", Interval: every.Milliseconds()})
		},
		Cancel: func() error { return b.command(backgroundCommand{Op: "cancel"}) },
		Notify: b.notify,
	}
}

func (b *backgroundRefresh) command(c backgroundCommand) error {
	msg, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return b.send(msg)
}

func (b *backgroundRefresh) notify(ctx context.Context, n driver.Notification) (bool, error) {
	c := backgroundCommand{Op: "notify", ID: n.ID, Title: n.Title, Body: n.Body, Silent: n.Silent,
		Repeat: int(n.Repeat), Actions: notificationActionsJSON(n.Actions), Sound: n.Sound.File}
	if !n.At.IsZero() {
		c.At = n.At.UnixMilli()
	}
	answer := make(chan bool, 1)
	b.mu.Lock()
	b.seq++
	c.Seq = b.seq
	b.answers[c.Seq] = answer
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.answers, c.Seq)
		b.mu.Unlock()
	}()
	if err := b.command(c); err != nil {
		return false, err
	}
	select {
	case shown := <-answer:
		return shown, nil
	case <-ctx.Done():
		return false, ctx.Err()
	}
}

// report takes one of the runtime's reports, starting a run on a goroutine of its own.
func (b *backgroundRefresh) report(payload []byte) {
	var r backgroundReport
	if err := json.Unmarshal(payload, &r); err != nil {
		logging.Errorf("nsgo: background refresh report: %v", err)
		return
	}
	switch r.Op {
	case "run":
		ctx, cancel := context.WithCancel(context.Background())
		b.mu.Lock()
		b.runs[r.Run] = cancel
		b.mu.Unlock()
		go b.run(ctx, r.Run)
	case "stop":
		b.mu.Lock()
		cancel := b.runs[r.Run]
		b.mu.Unlock()
		if cancel != nil {
			cancel()
		}
	case "notified":
		b.mu.Lock()
		answer := b.answers[r.Seq]
		delete(b.answers, r.Seq)
		b.mu.Unlock()
		if answer != nil {
			answer <- r.Shown
		}
	}
}

func (b *backgroundRefresh) run(ctx context.Context, id int64) {
	err := driver.RunBackgroundRefresh(ctx)
	b.mu.Lock()
	cancel := b.runs[id]
	delete(b.runs, id)
	b.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		logging.Errorf("nsgo: background refresh: %v", err)
	}
	if err := b.command(backgroundCommand{Op: "done", Run: id, OK: err == nil}); err != nil {
		logging.Errorf("nsgo: background refresh: %v", err)
	}
}

// close stops every run, as the runtime is gone.
func (b *backgroundRefresh) close() {
	b.mu.Lock()
	for _, cancel := range b.runs {
		cancel()
	}
	b.mu.Unlock()
}
