package tui

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCellClipboardBridgesTheTerminals(t *testing.T) {
	tr, events := fixture()
	var written []string
	reads, answers := 0, true
	tr.system = systemClipboard{
		write: func(text string) { written = append(written, text) },
		read:  func() bool { reads++; return answers },
	}
	last := func() driver.Event { return (*events)[len(*events)-1] }

	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemSetClipboard, Value: "app"}}})
	if !slices.Equal(written, []string{"app"}) {
		t.Fatalf("app write reached the terminal as %q", written)
	}
	n := len(*events)
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemReadClipboard, Count: 7, Clipboard: driver.ClipboardReadText}}})
	if len(*events) != n || reads != 1 {
		t.Fatalf("read answered before the terminal: %+v", (*events)[n:])
	}
	tr.clipboardAnswer("other app", true)
	if ev := last(); ev.Kind != driver.EventClipboard || ev.Count != 7 || ev.Text != "other app" {
		t.Fatalf("read answered %+v, want the terminal's text", ev)
	}

	// A terminal that does not answer leaves the process's copy.
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemReadClipboard, Count: 8, Clipboard: driver.ClipboardReadText}}})
	tr.clipboardAnswer("", false)
	if ev := last(); ev.Count != 8 || ev.Text != "other app" {
		t.Fatalf("unanswered read: %+v", ev)
	}
	answers = false
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemReadClipboard, Count: 9, Clipboard: driver.ClipboardReadHasText}}})
	if ev := last(); ev.Count != 9 || !ev.Finished {
		t.Fatalf("read without the terminal's clipboard: %+v", ev)
	}

	// The user's copy and paste in a field.
	answers = true
	v := tr.views[2]
	tr.setFocus(v)
	tr.key("a", "hello", driver.Modifiers{}, false)
	tr.key("a", "", driver.Modifiers{Control: true}, false)
	tr.key("c", "", driver.Modifiers{Control: true}, false)
	if written[len(written)-1] != "hello" {
		t.Fatalf("copy reached the terminal as %q", written)
	}
	tr.key("end", "", driver.Modifiers{}, false)
	tr.key("v", "", driver.Modifiers{Control: true}, false)
	if v.value != "hello" {
		t.Fatalf("pasted before the terminal answered: %q", v.value)
	}
	tr.clipboardAnswer(" world", true)
	if v.value != "hello world" {
		t.Fatalf("paste = %q", v.value)
	}

	// An expiry clears the terminal's clipboard only while it holds the
	// app's write.
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemSetClipboard, Value: "secret", On: true}}})
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{{Kind: driver.ItemClearClipboard, Value: "secret"}}})
	if got := written[len(written)-2:]; !slices.Equal(got, []string{"secret", ""}) {
		t.Fatalf("expiry wrote %q", got)
	}
}
