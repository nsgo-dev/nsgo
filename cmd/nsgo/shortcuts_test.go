package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	proj "github.com/nsgo-dev/nsgo/project"
)

func TestIOSShortcutsPlist(t *testing.T) {
	p := &project{
		Name: "Notes",
		ID:   "com.example.notes",
		Shortcuts: []proj.Shortcut{
			{ID: "new_note", Title: "New Note", Subtitle: "Blank document", Icon: "square.and.pencil", Link: "notes://new?mode=blank&src=quick"},
			{ID: "search", Title: "Search", Link: "notes://search"},
		},
	}

	got := p.iosShortcutsPlist(iOS)
	for _, want := range []string{
		"<key>UIApplicationShortcutItems</key>",
		"<key>UIApplicationShortcutItemType</key><string>new_note</string>",
		"<key>UIApplicationShortcutItemTitle</key><string>New Note</string>",
		"<key>UIApplicationShortcutItemSubtitle</key><string>Blank document</string>",
		"<key>UIApplicationShortcutItemIconSymbolName</key><string>square.and.pencil</string>",
		"<key>nsgo.link</key><string>notes://new?mode=blank&amp;src=quick</string>",
		"<key>UIApplicationShortcutItemType</key><string>search</string>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("iosShortcutsPlist missing %s:\n%s", want, got)
		}
	}

	if tv := p.iosShortcutsPlist(tvOS); tv != "" {
		t.Errorf("tvOS should omit shortcuts plist, got:\n%s", tv)
	}
	clip := &project{Config: p.Config, clipParent: p.ID}
	if c := clip.iosShortcutsPlist(iOS); c != "" {
		t.Errorf("App Clip should omit shortcuts plist, got:\n%s", c)
	}

	path := filepath.Join(t.TempDir(), "Info.plist")
	if err := writePlist(path, p, iosPlist, got); err != nil {
		t.Fatalf("writePlist: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "UIApplicationShortcutItems") {
		t.Fatalf("Info.plist missing UIApplicationShortcutItems:\n%s", data)
	}
}
