package main

import (
	"slices"
	"testing"
)

// TestPublishSubcommands pins the subcommand names that publish routes to their own handlers instead of runStorePublish.
func TestPublishSubcommands(t *testing.T) {
	want := []string{"agreements", "apple", "appstore", "games", "itch", "miniprogram", "preflight", "promote", "release", "reports", "review", "reviews", "sandbox", "status", "vitals"}
	got := make([]string, 0, len(publishSubcommands))
	for name, run := range publishSubcommands {
		if run == nil {
			t.Errorf("publish subcommand %q has no handler", name)
		}
		got = append(got, name)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("publish subcommands = %q, want %q", got, want)
	}
}

// TestSignSubcommands pins the subcommand names that sign routes to their own handlers instead of runSignCommand.
func TestSignSubcommands(t *testing.T) {
	want := []string{"feed", "updates"}
	got := make([]string, 0, len(signSubcommands))
	for name, run := range signSubcommands {
		if run == nil {
			t.Errorf("sign subcommand %q has no handler", name)
		}
		got = append(got, name)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("sign subcommands = %q, want %q", got, want)
	}
}
