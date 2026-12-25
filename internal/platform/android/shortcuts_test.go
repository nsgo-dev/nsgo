package android

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestAppShortcutsCommandsAndReplies(t *testing.T) {
	commands := make(chan shortcutsCommand, 4)
	a := newAppShortcuts(func(msg []byte) error {
		var c shortcutsCommand
		if err := json.Unmarshal(msg, &c); err != nil {
			t.Errorf("unmarshal shortcuts command %s: %v", msg, err)
		}
		commands <- c
		return nil
	})
	host := a.host()

	// Success, unavailable, and system error replies.
	for _, tc := range []struct {
		reply string
		want  func(error) bool
	}{
		{"", func(err error) bool { return err == nil }},
		{shortcutsUnavailable, func(err error) bool { return errors.Is(err, driver.ErrShortcutsUnavailable) }},
		{"rate limited by system", func(err error) bool { return err != nil && strings.Contains(err.Error(), "rate limited") }},
	} {
		result := make(chan error, 1)
		go func() {
			result <- host.Set([]driver.AppShortcut{
				{ID: "new", Title: "New Note", Subtitle: "Blank", Icon: "ic_add", Link: "myapp://notes/new"},
			})
		}()
		c := <-commands
		if c.Seq == 0 || len(c.Shortcuts) != 1 || c.Shortcuts[0].ID != "new" || c.Shortcuts[0].Link != "myapp://notes/new" {
			t.Fatalf("shortcuts command = %+v", c)
		}
		payload, _ := json.Marshal(shortcutsReply{Seq: c.Seq, Error: tc.reply})
		a.report(payload)
		if err := <-result; !tc.want(err) {
			t.Errorf("reply %q returned %v", tc.reply, err)
		}
	}

	// Clearing dynamic shortcuts sends an empty list.
	result := make(chan error, 1)
	go func() { result <- host.Set(nil) }()
	c := <-commands
	if len(c.Shortcuts) != 0 {
		t.Fatalf("clear sent %+v, want empty", c.Shortcuts)
	}
	payload, _ := json.Marshal(shortcutsReply{Seq: c.Seq})
	a.report(payload)
	if err := <-result; err != nil {
		t.Fatalf("clear returned %v", err)
	}

	// Closing unblocks pending calls and rejects subsequent ones.
	pending := make(chan error, 1)
	go func() { pending <- host.Set(nil) }()
	<-commands
	a.close()
	if err := <-pending; !errors.Is(err, driver.ErrShortcutsUnavailable) {
		t.Fatalf("pending Set after close = %v, want ErrShortcutsUnavailable", err)
	}
	if err := host.Set(nil); !errors.Is(err, driver.ErrShortcutsUnavailable) {
		t.Fatalf("Set on closed host = %v, want ErrShortcutsUnavailable", err)
	}
}

func TestAppShortcutsJavaRuntimeContract(t *testing.T) {
	testhost.RequireSource(t)
	read := func(name string) string {
		data, err := os.ReadFile("java/dev/oneo/nsgo/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	shortcuts, engine, activity := read("Shortcuts.java"), read("NsgoEngine.java"), read("NsgoActivity.java")
	for _, want := range []string{
		"ShortcutManager.class",
		"setDynamicShortcuts(",
		"getManifestShortcuts()",
		"getDynamicShortcuts()",
		"getPinnedShortcuts()",
		"reportShortcutUsed(",
		"Protocol.APP_SHORTCUTS_REPLY",
	} {
		if !strings.Contains(shortcuts, want) {
			t.Errorf("Shortcuts.java lacks %s", want)
		}
	}
	for _, want := range []string{"Protocol.EXT_APP_SHORTCUTS", "Shortcuts.message("} {
		if !strings.Contains(engine, want) {
			t.Errorf("NsgoEngine.java lacks %s", want)
		}
	}
	for _, want := range []string{"Shortcuts.ACTION", "Shortcuts.resolveLink("} {
		if !strings.Contains(activity, want) {
			t.Errorf("NsgoActivity.java lacks %s", want)
		}
	}
}
