package core

import (
	"errors"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSearchIndexUnavailableAndValidation(t *testing.T) {
	driver.ConnectSearchIndex(nil)

	if err := IndexItems(); !errors.Is(err, ErrSearchIndexUnavailable) || !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("IndexItems() without host = %v, want ErrSearchIndexUnavailable (wrapping ErrUnsupported)", err)
	}
	if err := RemoveIndexedItems("a"); !errors.Is(err, ErrSearchIndexUnavailable) {
		t.Fatalf("RemoveIndexedItems without host = %v, want ErrSearchIndexUnavailable", err)
	}
	if err := RemoveAllIndexedItems(); !errors.Is(err, ErrSearchIndexUnavailable) {
		t.Fatalf("RemoveAllIndexedItems without host = %v, want ErrSearchIndexUnavailable", err)
	}

	// Validation fails before host check.
	for _, bad := range []SearchItem{
		{ID: "", Title: "Prod", Link: "myapp://servers/prod"},
		{ID: "s1", Title: "", Link: "myapp://servers/prod"},
		{ID: "s1", Title: "Prod", Link: ""},
		{ID: "s1", Title: "Prod", Link: "no-scheme"},
		{ID: "s1", Title: "Prod", Link: "javascript:alert(1)"},
		{ID: "s1", Title: "Prod", Link: "myapp://bad link"},
	} {
		if err := IndexItems(bad); !errors.Is(err, ErrSearchItem) {
			t.Errorf("IndexItems(%+v) = %v, want ErrSearchItem", bad, err)
		}
	}
	if err := RemoveIndexedItems("ok", ""); !errors.Is(err, ErrSearchItem) {
		t.Errorf("RemoveIndexedItems empty id = %v, want ErrSearchItem", err)
	}
}

func TestSearchIndexHostRoundTripAndEnv(t *testing.T) {
	var indexed []driver.SearchItem
	var removed []string
	cleared := false

	disconnect, ok := driver.ConnectSearchIndexTest(&driver.SearchIndexHost{
		Index: func(items []driver.SearchItem) error {
			indexed = items
			return nil
		},
		Remove: func(ids []string) error {
			removed = ids
			return nil
		},
		RemoveAll: func() error {
			cleared = true
			return nil
		},
	})
	if !ok {
		t.Fatal("ConnectSearchIndexTest failed")
	}
	defer disconnect()

	cx := NewRoot(RootOptions{})
	defer cx.Dispose()
	if !cx.Env().CanIndexItems() {
		t.Fatal("Env.CanIndexItems() = false with host connected")
	}

	kws := []string{"prod", " ", "us-east"}
	if err := IndexItems(SearchItem{
		ID:       "srv-1",
		Title:    "Production",
		Subtitle: "us-east-1",
		Keywords: kws,
		Link:     "myapp://servers/prod",
	}); err != nil {
		t.Fatalf("IndexItems: %v", err)
	}
	kws[0] = "mutated"
	if len(indexed) != 1 || indexed[0].ID != "srv-1" || !slices.Equal(indexed[0].Keywords, []string{"prod", "us-east"}) {
		t.Fatalf("indexed = %+v", indexed)
	}

	if err := RemoveIndexedItems("srv-1"); err != nil {
		t.Fatalf("RemoveIndexedItems: %v", err)
	}
	if !slices.Equal(removed, []string{"srv-1"}) {
		t.Fatalf("removed = %v", removed)
	}

	if err := RemoveAllIndexedItems(); err != nil {
		t.Fatalf("RemoveAllIndexedItems: %v", err)
	}
	if !cleared {
		t.Fatal("RemoveAll was not called")
	}
}

func TestShortcutsUnavailableAndValidation(t *testing.T) {
	driver.ConnectAppShortcuts(nil)

	if err := SetShortcuts(); !errors.Is(err, ErrShortcutsUnavailable) || !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("SetShortcuts() without host = %v, want ErrShortcutsUnavailable (wrapping ErrUnsupported)", err)
	}

	for _, bad := range [][]Shortcut{
		{{ID: "", Title: "New", Link: "myapp://new"}},
		{{ID: "new", Title: "", Link: "myapp://new"}},
		{{ID: "new", Title: "New", Link: ""}},
		{{ID: "new", Title: "New", Link: "file:///etc/passwd"}},
		{{ID: "dup", Title: "One", Link: "myapp://1"}, {ID: "dup", Title: "Two", Link: "myapp://2"}},
	} {
		if err := SetShortcuts(bad...); !errors.Is(err, ErrShortcut) {
			t.Errorf("SetShortcuts(%+v) = %v, want ErrShortcut", bad, err)
		}
	}
}

func TestShortcutsHostRoundTripAndEnv(t *testing.T) {
	var got []driver.AppShortcut
	disconnect, ok := driver.ConnectAppShortcutsTest(&driver.AppShortcutsHost{
		Set: func(shortcuts []driver.AppShortcut) error {
			got = shortcuts
			return nil
		},
	})
	if !ok {
		t.Fatal("ConnectAppShortcutsTest failed")
	}
	defer disconnect()

	cx := NewRoot(RootOptions{})
	defer cx.Dispose()
	if !cx.Env().CanSetShortcuts() {
		t.Fatal("Env.CanSetShortcuts() = false with host connected")
	}

	if err := SetShortcuts(
		Shortcut{ID: "new", Title: "New Note", Subtitle: "Blank document", Icon: "square.and.pencil", Link: "myapp://notes/new"},
		Shortcut{ID: "search", Title: "Search", Icon: "magnifyingglass", Link: "myapp://search"},
	); err != nil {
		t.Fatalf("SetShortcuts: %v", err)
	}
	if len(got) != 2 || got[0].ID != "new" || got[0].Icon != "square.and.pencil" || got[1].Link != "myapp://search" {
		t.Fatalf("got shortcuts = %+v", got)
	}

	// Clearing dynamic shortcuts sends an empty slice.
	if err := SetShortcuts(); err != nil {
		t.Fatalf("SetShortcuts() clear: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("cleared shortcuts = %+v, want empty", got)
	}
}
