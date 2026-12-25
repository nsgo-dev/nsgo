package driver

import "testing"

func TestSearchIndexHostLifecycle(t *testing.T) {
	defer ConnectSearchIndex(nil)
	if CurrentSearchIndexHost() != nil {
		t.Fatal("initial search index host should be nil")
	}

	platform := &SearchIndexHost{}
	ConnectSearchIndex(platform)
	if got := CurrentSearchIndexHost(); got != platform {
		t.Fatalf("CurrentSearchIndexHost() = %p, want %p", got, platform)
	}

	testHost := &SearchIndexHost{}
	disconnect, ok := ConnectSearchIndexTest(testHost)
	if !ok {
		t.Fatal("ConnectSearchIndexTest failed")
	}
	if got := CurrentSearchIndexHost(); got != testHost {
		t.Fatalf("test host did not override platform host: got %p, want %p", got, testHost)
	}
	if _, ok := ConnectSearchIndexTest(&SearchIndexHost{}); ok {
		t.Fatal("second concurrent ConnectSearchIndexTest succeeded")
	}

	disconnect()
	if got := CurrentSearchIndexHost(); got != platform {
		t.Fatalf("after disconnect CurrentSearchIndexHost() = %p, want %p", got, platform)
	}
	ConnectSearchIndex(nil)
	if CurrentSearchIndexHost() != nil {
		t.Fatal("host should be nil after ConnectSearchIndex(nil)")
	}
}

func TestAppShortcutsHostLifecycle(t *testing.T) {
	defer ConnectAppShortcuts(nil)
	if CurrentAppShortcutsHost() != nil {
		t.Fatal("initial app shortcuts host should be nil")
	}

	platform := &AppShortcutsHost{}
	ConnectAppShortcuts(platform)
	if got := CurrentAppShortcutsHost(); got != platform {
		t.Fatalf("CurrentAppShortcutsHost() = %p, want %p", got, platform)
	}

	testHost := &AppShortcutsHost{}
	disconnect, ok := ConnectAppShortcutsTest(testHost)
	if !ok {
		t.Fatal("ConnectAppShortcutsTest failed")
	}
	if got := CurrentAppShortcutsHost(); got != testHost {
		t.Fatalf("test host did not override platform host: got %p, want %p", got, testHost)
	}
	if _, ok := ConnectAppShortcutsTest(&AppShortcutsHost{}); ok {
		t.Fatal("second concurrent ConnectAppShortcutsTest succeeded")
	}

	disconnect()
	if got := CurrentAppShortcutsHost(); got != platform {
		t.Fatalf("after disconnect CurrentAppShortcutsHost() = %p, want %p", got, platform)
	}
	ConnectAppShortcuts(nil)
	if CurrentAppShortcutsHost() != nil {
		t.Fatal("host should be nil after ConnectAppShortcuts(nil)")
	}
}
