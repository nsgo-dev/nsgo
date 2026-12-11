package android

import (
	"encoding/json"
	"errors"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
)

type shortcutWire struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
	Icon     string `json:"icon,omitempty"`
	Link     string `json:"link"`
}

type shortcutsCommand struct {
	Seq       uint64         `json:"seq"`
	Shortcuts []shortcutWire `json:"shortcuts"`
}

type shortcutsReply struct {
	Seq   uint64 `json:"seq"`
	Error string `json:"error"`
}

const shortcutsUnavailable = "unavailable"

// appShortcuts is the Android host of core.SetShortcuts, over the runtime's
// pipe via extAppShortcuts / msgAppShortcutsReply.
type appShortcuts struct {
	send   func([]byte) error
	closed chan struct{}

	mu      sync.Mutex
	seq     uint64
	answers map[uint64]chan shortcutsReply
	ended   bool
}

func newAppShortcuts(send func([]byte) error) *appShortcuts {
	return &appShortcuts{
		send:    send,
		closed:  make(chan struct{}),
		answers: map[uint64]chan shortcutsReply{},
	}
}

func (a *appShortcuts) host() *driver.AppShortcutsHost {
	return &driver.AppShortcutsHost{
		Set: a.set,
	}
}

func (a *appShortcuts) set(shortcuts []driver.AppShortcut) error {
	wire := make([]shortcutWire, len(shortcuts))
	for i, s := range shortcuts {
		wire[i] = shortcutWire{
			ID:       s.ID,
			Title:    s.Title,
			Subtitle: s.Subtitle,
			Icon:     s.Icon,
			Link:     s.Link,
		}
	}
	answer := make(chan shortcutsReply, 1)
	a.mu.Lock()
	if a.ended {
		a.mu.Unlock()
		return driver.ErrShortcutsUnavailable
	}
	a.seq++
	seq := a.seq
	a.answers[seq] = answer
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(a.answers, seq)
		a.mu.Unlock()
	}()

	msg, err := json.Marshal(shortcutsCommand{Seq: seq, Shortcuts: wire})
	if err != nil {
		return err
	}
	if err := a.send(msg); err != nil {
		return err
	}
	select {
	case r := <-answer:
		switch r.Error {
		case "":
			return nil
		case shortcutsUnavailable:
			return driver.ErrShortcutsUnavailable
		default:
			return errors.New("app shortcuts: " + r.Error)
		}
	case <-a.closed:
		return driver.ErrShortcutsUnavailable
	}
}

func (a *appShortcuts) report(payload []byte) {
	var r shortcutsReply
	if err := json.Unmarshal(payload, &r); err != nil {
		logging.Errorf("nsgo: app shortcuts reply: %v", err)
		return
	}
	a.mu.Lock()
	answer := a.answers[r.Seq]
	delete(a.answers, r.Seq)
	a.mu.Unlock()
	if answer != nil {
		answer <- r
	}
}

func (a *appShortcuts) close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ended {
		return
	}
	a.ended = true
	close(a.closed)
}
