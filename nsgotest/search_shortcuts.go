package nsgotest

import (
	"slices"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// SearchIndex enables the headless Spotlight / system search index model for
// this test app: Env.CanIndexItems reports true, core.IndexItems,
// core.RemoveIndexedItems and core.RemoveAllIndexedItems update
// App.IndexedItems, and App.OpenIndexedItem delivers an indexed item's Link
// through core.Scope.OnOpenLinks. The host is process-wide, so tests using it
// must run one at a time.
func SearchIndex() Option {
	return func(a *App) { a.searchIndex = &searchIndexModel{} }
}

type searchIndexModel struct {
	mu    sync.Mutex
	items []core.SearchItem
}

func (m *searchIndexModel) connect(a *App) {
	a.t.Helper()
	host := &driver.SearchIndexHost{
		Index: func(items []driver.SearchItem) error {
			m.mu.Lock()
			defer m.mu.Unlock()
			for _, it := range items {
				entry := core.SearchItem{
					ID:       it.ID,
					Title:    it.Title,
					Subtitle: it.Subtitle,
					Keywords: slices.Clone(it.Keywords),
					Link:     it.Link,
				}
				if i := slices.IndexFunc(m.items, func(e core.SearchItem) bool { return e.ID == entry.ID }); i >= 0 {
					m.items[i] = entry
				} else {
					m.items = append(m.items, entry)
				}
			}
			return nil
		},
		Remove: func(ids []string) error {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.items = slices.DeleteFunc(m.items, func(e core.SearchItem) bool {
				return slices.Contains(ids, e.ID)
			})
			return nil
		},
		RemoveAll: func() error {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.items = nil
			return nil
		},
	}
	disconnect, ok := driver.ConnectSearchIndexTest(host)
	if !ok {
		a.t.Fatal("nsgotest: another app owns the search index; run SearchIndex tests one at a time")
		return
	}
	a.t.Cleanup(disconnect)
}

// IndexedItems returns a snapshot of the items currently indexed via
// core.IndexItems, in insertion order (updated in place when re-indexed by ID).
// It requires the SearchIndex option.
func (a *App) IndexedItems() []core.SearchItem {
	a.t.Helper()
	if a.searchIndex == nil {
		a.t.Fatal("nsgotest: IndexedItems needs the SearchIndex option")
		return nil
	}
	a.searchIndex.mu.Lock()
	defer a.searchIndex.mu.Unlock()
	out := make([]core.SearchItem, len(a.searchIndex.items))
	for i, it := range a.searchIndex.items {
		it.Keywords = slices.Clone(it.Keywords)
		out[i] = it
	}
	return out
}

// OpenIndexedItem simulates the user choosing the indexed search item named id
// from system search, delivering its Link through core.Scope.OnOpenLinks. It
// requires the SearchIndex option and fails if id is not currently indexed.
func (a *App) OpenIndexedItem(id string) {
	a.t.Helper()
	if a.searchIndex == nil {
		a.t.Fatal("nsgotest: OpenIndexedItem needs the SearchIndex option")
		return
	}
	a.searchIndex.mu.Lock()
	i := slices.IndexFunc(a.searchIndex.items, func(e core.SearchItem) bool { return e.ID == id })
	var link string
	if i >= 0 {
		link = a.searchIndex.items[i].Link
	}
	a.searchIndex.mu.Unlock()
	if i < 0 {
		a.t.Fatalf("nsgotest: no indexed search item %q", id)
		return
	}
	a.OpenLinks(link)
}

// AppShortcuts enables the headless app shortcuts model for this test app,
// optionally seeded with static shortcuts as declared in nsgo.yaml:
// Env.CanSetShortcuts reports true, core.SetShortcuts updates App.Shortcuts
// without altering static shortcuts, and App.OpenShortcut delivers either a
// dynamic or static shortcut's Link through core.Scope.OnOpenLinks. The host is
// process-wide, so tests using it must run one at a time.
func AppShortcuts(static ...core.Shortcut) Option {
	return func(a *App) {
		a.appShortcuts = &appShortcutsModel{static: slices.Clone(static)}
	}
}

type appShortcutsModel struct {
	mu      sync.Mutex
	static  []core.Shortcut
	dynamic []core.Shortcut
}

func (m *appShortcutsModel) connect(a *App) {
	a.t.Helper()
	host := &driver.AppShortcutsHost{
		Set: func(shortcuts []driver.AppShortcut) error {
			m.mu.Lock()
			defer m.mu.Unlock()
			out := make([]core.Shortcut, len(shortcuts))
			for i, s := range shortcuts {
				out[i] = core.Shortcut{
					ID:       s.ID,
					Title:    s.Title,
					Subtitle: s.Subtitle,
					Icon:     s.Icon,
					Link:     s.Link,
				}
			}
			m.dynamic = out
			return nil
		},
	}
	disconnect, ok := driver.ConnectAppShortcutsTest(host)
	if !ok {
		a.t.Fatal("nsgotest: another app owns app shortcuts; run AppShortcuts tests one at a time")
		return
	}
	a.t.Cleanup(disconnect)
}

// Shortcuts returns a snapshot of the dynamic shortcuts last set with
// core.SetShortcuts. It requires the AppShortcuts option.
func (a *App) Shortcuts() []core.Shortcut {
	a.t.Helper()
	if a.appShortcuts == nil {
		a.t.Fatal("nsgotest: Shortcuts needs the AppShortcuts option")
		return nil
	}
	a.appShortcuts.mu.Lock()
	defer a.appShortcuts.mu.Unlock()
	return slices.Clone(a.appShortcuts.dynamic)
}

// OpenShortcut simulates the user activating the dynamic or static shortcut
// named id from the home screen or launcher, delivering its Link through
// core.Scope.OnOpenLinks. It requires the AppShortcuts option and fails if id
// matches no dynamic or static shortcut.
func (a *App) OpenShortcut(id string) {
	a.t.Helper()
	if a.appShortcuts == nil {
		a.t.Fatal("nsgotest: OpenShortcut needs the AppShortcuts option")
		return
	}
	a.appShortcuts.mu.Lock()
	var link string
	found := false
	for _, list := range [][]core.Shortcut{a.appShortcuts.dynamic, a.appShortcuts.static} {
		if i := slices.IndexFunc(list, func(s core.Shortcut) bool { return s.ID == id }); i >= 0 {
			link = list[i].Link
			found = true
			break
		}
	}
	a.appShortcuts.mu.Unlock()
	if !found {
		a.t.Fatalf("nsgotest: no shortcut %q", id)
		return
	}
	a.OpenLinks(link)
}
