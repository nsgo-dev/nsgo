package main

import (
	"strings"
	"testing"
)

func TestWelcomeCommands(t *testing.T) {
	for _, tc := range []struct {
		app  bool
		want []string
		skip string
	}{
		{false, []string{"nsgo init hello", "nsgo dev hello", "nsgo build hello"}, "nsgo test"},
		{true, []string{"nsgo dev", "nsgo test", "nsgo build"}, "hello"},
	} {
		got := captureStderr(t, func() { welcome(80, "v1.2.3", tc.app) })
		for _, s := range append(tc.want, "NSGo", "v1.2.3", "nsgo doctor", "nsgo help", "https://nsgo.dev/docs/") {
			if !strings.Contains(got, s) {
				t.Errorf("welcome missing %q in %q", s, got)
			}
		}
		if strings.Contains(got, tc.skip) || strings.Contains(got, "\x1b") {
			t.Errorf("unexpected command or escape sequence in %q", got)
		}
	}
}

func TestWelcomeFitsTerminal(t *testing.T) {
	for _, width := range []int{16, 20, 32, 48, 53, 60, 80} {
		got := captureStderr(t, func() { welcome(width, "v0.1.0-nightly.20261217", false) })
		if !strings.Contains(got, "nsgo help") || width >= 20 && !strings.Contains(got, "nsgo init hello") {
			t.Errorf("missing commands at %d columns in %q", width, got)
		}
		for line := range strings.SplitSeq(got, "\n") {
			if runeWidth(line) > width {
				t.Errorf("line exceeds %d columns: %q", width, line)
			}
		}
	}
}

func TestRedirectedWelcomeKeepsUsage(t *testing.T) {
	dir := t.TempDir()
	got, code := runNsgo(t, dir, dir, nil)
	help, _ := runNsgo(t, dir, dir, nil, "help")
	if code != 2 || got != help || !strings.HasPrefix(got, "usage:") {
		t.Fatalf("redirected nsgo exited %d, expected the full usage and exit 2", code)
	}
}
