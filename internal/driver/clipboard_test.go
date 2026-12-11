package driver

import (
	"strings"
	"testing"
	"time"
)

func TestMemoryClipboardClearsOnlyWhatItStillHolds(t *testing.T) {
	var c MemoryClipboard
	c.Take(&MountItem{Kind: ItemSetClipboard, Value: "secret", On: true, Time: time.Minute})
	if c.Text != "secret" || !c.Sensitive {
		t.Fatalf("after a sensitive write: %q sensitive %t", c.Text, c.Sensitive)
	}
	c.Take(&MountItem{Kind: ItemSetClipboard, Value: "later"})
	if c.Sensitive {
		t.Fatal("a plain write kept the sensitive mark")
	}
	c.Take(&MountItem{Kind: ItemClearClipboard, Value: "secret"})
	if c.Text != "later" {
		t.Fatalf("an expired write cleared a later copy: %q", c.Text)
	}
	c.Take(&MountItem{Kind: ItemSetClipboard, Value: "secret", On: true})
	count := c.ChangeCount
	c.Take(&MountItem{Kind: ItemClearClipboard, Value: "secret"})
	if c.Text != "" || c.Sensitive || c.Items != nil || c.ChangeCount != count+1 {
		t.Fatalf("after the clear: %q sensitive %t items %v count %d", c.Text, c.Sensitive, c.Items, c.ChangeCount)
	}
}

func TestTraceHidesSecretClipboardText(t *testing.T) {
	for _, it := range []MountItem{
		{Kind: ItemSetClipboard, Value: "hunter2", On: true},
		{Kind: ItemSetClipboard, Value: "hunter2", Time: time.Second},
		{Kind: ItemClearClipboard, Value: "hunter2"},
	} {
		if line := it.TraceLine(); strings.Contains(line, "hunter2") {
			t.Errorf("trace shows the secret: %s", line)
		}
	}
	plain := MountItem{Kind: ItemSetClipboard, Value: "hello"}
	if line := plain.TraceLine(); !strings.Contains(line, "hello") {
		t.Errorf("trace of a plain write %q lacks its text", line)
	}
}
