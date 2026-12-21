//go:build darwin && !ios

package macos

import (
	"slices"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

const (
	toolbarIdentifier      = "nsgo.window.toolbar"
	toolbarSearchItemID    = "nsgo.header.search"
	toolbarScopesItemID    = "nsgo.header.search.scopes"
	toolbarFlexSpaceItemID = "NSToolbarFlexibleSpaceItem"
)

type windowToolbarSearch struct {
	toolbar      objc.ID // NSToolbar
	delegate     objc.ID // NsgoToolbarSearchDelegate
	searchItem   objc.ID // NSSearchToolbarItem
	searchField  objc.ID // NSSearchField
	scopeItem    objc.ID // NSToolbarItem
	scopeControl objc.ID // NSSegmentedControl
	hasScopeItem bool
	activeID     driver.NodeID
	applied      *driver.ScreenSearchConfig
	syncing      bool
}

var (
	toolbarSearchOnce        sync.Once
	classToolbarSearchDeleg  objc.Class
	toolbarSearchByDelegate  = map[objc.ID]*surface{}
	toolbarSearchByField     = map[objc.ID]*surface{}
	selToolbarScopeChanged   = sel("nsgoHeaderScopeChanged:")
	selToolbarInsertNewline  = sel("insertNewline:")
	selToolbarCancelOp       = sel("cancelOperation:")
	selToolbarSetStringValue = sel("setStringValue:")
)

func ensureToolbarSearchClass() {
	toolbarSearchOnce.Do(func() {
		classToolbarSearchDeleg = register("NsgoToolbarSearchDelegate", apple.Class("NSObject"), nil, []objc.MethodDef{
			{Cmd: sel("toolbarDefaultItemIdentifiers:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) objc.ID {
				return toolbarIdentifiers(toolbarSearchByDelegate[self])
			}},
			{Cmd: sel("toolbarAllowedItemIdentifiers:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID) objc.ID {
				return toolbarIdentifiers(toolbarSearchByDelegate[self])
			}},
			{Cmd: sel("toolbar:itemForItemIdentifier:willBeInsertedIntoToolbar:"), Fn: func(self objc.ID, _ objc.SEL, _ objc.ID, ident objc.ID, _ bool) objc.ID {
				s := toolbarSearchByDelegate[self]
				if s == nil || s.toolbarSearch == nil {
					return 0
				}
				switch apple.GoString(ident) {
				case toolbarSearchItemID:
					return s.toolbarSearch.searchItem
				case toolbarScopesItemID:
					return s.toolbarSearch.scopeItem
				default:
					return 0
				}
			}},
			{Cmd: sel("controlTextDidChange:"), Fn: func(_ objc.ID, _ objc.SEL, notif objc.ID) {
				field := ffi.GetID(notif, sel("object"))
				s := toolbarSearchByField[field]
				if s == nil || s.toolbarSearch == nil || s.toolbarSearch.syncing || s.toolbarSearch.activeID == 0 {
					return
				}
				text := apple.GoString(ffi.GetID(field, sel("stringValue")))
				s.engine.Dispatch(driver.Event{
					Kind:  driver.EventScreenSearch,
					ID:    s.toolbarSearch.activeID,
					Index: driver.ScreenSearchChange,
					Text:  text,
				})
			}},
			{Cmd: sel("searchFieldDidEndSearching:"), Fn: func(_ objc.ID, _ objc.SEL, field objc.ID) {
				s := toolbarSearchByField[field]
				if s == nil || s.toolbarSearch == nil || s.toolbarSearch.syncing || s.toolbarSearch.activeID == 0 {
					return
				}
				s.engine.Dispatch(driver.Event{
					Kind:  driver.EventScreenSearch,
					ID:    s.toolbarSearch.activeID,
					Index: driver.ScreenSearchCancel,
				})
			}},
			{Cmd: sel("control:textView:doCommandBySelector:"), Fn: func(_ objc.ID, _ objc.SEL, control, _ objc.ID, command objc.SEL) bool {
				s := toolbarSearchByField[control]
				if s == nil || s.toolbarSearch == nil || s.toolbarSearch.activeID == 0 {
					return false
				}
				switch command {
				case selToolbarInsertNewline:
					text := apple.GoString(ffi.GetID(control, sel("stringValue")))
					s.engine.Dispatch(driver.Event{
						Kind:  driver.EventScreenSearch,
						ID:    s.toolbarSearch.activeID,
						Index: driver.ScreenSearchSubmit,
						Text:  text,
					})
					return true
				case selToolbarCancelOp:
					ts := s.toolbarSearch
					ts.syncing = true
					ffi.SendID(control, selToolbarSetStringValue, apple.NSString(""))
					ts.syncing = false
					if s.window != 0 {
						ffi.SendID(s.window, sel("makeFirstResponder:"), objc.ID(0))
					}
					s.engine.Dispatch(driver.Event{
						Kind:  driver.EventScreenSearch,
						ID:    ts.activeID,
						Index: driver.ScreenSearchCancel,
					})
					return true
				}
				return false
			}},
			{Cmd: selToolbarScopeChanged, Fn: func(self objc.ID, _ objc.SEL, sender objc.ID) {
				s := toolbarSearchByDelegate[self]
				if s == nil || s.toolbarSearch == nil || s.toolbarSearch.syncing || s.toolbarSearch.activeID == 0 {
					return
				}
				idx := ffi.GetInt(sender, sel("selectedSegment"))
				if idx < 0 {
					return
				}
				s.engine.Dispatch(driver.Event{
					Kind:  driver.EventScreenSearch,
					ID:    s.toolbarSearch.activeID,
					Index: driver.ScreenSearchScope,
					Count: uint32(idx),
				})
			}},
		})
	})
}

func toolbarIdentifiers(s *surface) objc.ID {
	arr := ffi.GetID(objc.ID(apple.Class("NSMutableArray")), selNew)
	ffi.SendID(arr, sel("addObject:"), apple.NSString(toolbarFlexSpaceItemID))
	if s != nil && s.toolbarSearch != nil && s.toolbarSearch.hasScopeItem {
		ffi.SendID(arr, sel("addObject:"), apple.NSString(toolbarScopesItemID))
	}
	ffi.SendID(arr, sel("addObject:"), apple.NSString(toolbarSearchItemID))
	ffi.Send(arr, sel("autorelease"))
	return arr
}

// screenState is an ItemScreen view's header: whether it is hidden, and its native toolbar search config. Only Screen views allocate one, so every other view pays a single pointer.
type screenState struct {
	headerHidden bool
	search       *driver.ScreenSearchConfig
}

func cloneScreenSearch(c *driver.ScreenSearchConfig) *driver.ScreenSearchConfig {
	if c == nil {
		return nil
	}
	cp := *c
	cp.Scopes = slices.Clone(c.Scopes)
	return &cp
}

// activeScreenSearch returns the topmost visible screen carrying a native
// ScreenSearchConfig, or (0, nil) when none is visible.
func activeScreenSearch(views []*view) (driver.NodeID, *driver.ScreenSearchConfig) {
	var activeID driver.NodeID
	var active *driver.ScreenSearchConfig
	for _, v := range views {
		if v == nil || v.screen == nil || v.screen.search == nil || v.screen.headerHidden {
			continue
		}
		if viewTreeHidden(v) {
			continue
		}
		activeID = v.id
		active = v.screen.search
	}
	return activeID, active
}

func viewTreeHidden(v *view) bool {
	for p := v; p != nil; p = p.up {
		if p.viewStyle().Hidden {
			return true
		}
	}
	return false
}

// clampMacSearchScope clamps idx to a valid segment index for scopes, or -1 if empty.
func clampMacSearchScope(idx int, scopes []string) int {
	if len(scopes) == 0 {
		return -1
	}
	if idx < 0 {
		return 0
	}
	if idx >= len(scopes) {
		return len(scopes) - 1
	}
	return idx
}

func (s *surface) canHostToolbarSearch() bool {
	return s.window != 0 && !s.embedded && !s.transparent && s.kind == driver.SurfaceWindow
}

// syncWindowSearch attaches, updates, or detaches the window's NSToolbar
// hosting NSSearchToolbarItem for the currently active visible screen.
func (s *surface) syncWindowSearch() {
	if !s.canHostToolbarSearch() {
		return
	}
	id, cfg := activeScreenSearch(s.views)
	if id == 0 || cfg == nil {
		s.clearWindowSearch()
		return
	}
	ts := s.toolbarSearch
	if ts == nil {
		ts = s.createWindowToolbarSearch(len(cfg.Scopes) > 0)
		if ts == nil {
			return
		}
		s.toolbarSearch = ts
	}
	ts.activeID = id
	wantScopes := len(cfg.Scopes) > 0
	if wantScopes != ts.hasScopeItem {
		ts.hasScopeItem = wantScopes
		if wantScopes {
			// Insert scope control right before the search item (index 1, after flexible space).
			ffi.SendIDInt(ts.toolbar, sel("insertItemWithItemIdentifier:atIndex:"), apple.NSString(toolbarScopesItemID), 1)
		} else {
			ffi.SendInt(ts.toolbar, sel("removeItemAtIndex:"), 1)
		}
	}
	field := ts.searchField
	if ts.applied == nil || ts.applied.Placeholder != cfg.Placeholder {
		ffi.SendID(field, sel("setPlaceholderString:"), apple.NSString(cfg.Placeholder))
	}
	if ts.applied == nil || ts.applied.TestID != cfg.TestID {
		ffi.SendID(field, sel("setAccessibilityIdentifier:"), apple.NSString(cfg.TestID))
	}
	if apple.GoString(ffi.GetID(field, sel("stringValue"))) != cfg.Text {
		ts.syncing = true
		ffi.SendID(field, selToolbarSetStringValue, apple.NSString(cfg.Text))
		ts.syncing = false
	}
	if wantScopes {
		seg := ts.scopeControl
		if ts.applied == nil || !slices.Equal(ts.applied.Scopes, cfg.Scopes) {
			ffi.SendInt(seg, sel("setSegmentCount:"), len(cfg.Scopes))
			for i, title := range cfg.Scopes {
				ffi.SendIDInt(seg, sel("setLabel:forSegment:"), apple.NSString(title), i)
			}
			ffi.Send(seg, sel("sizeToFit"))
		}
		if idx := clampMacSearchScope(cfg.SelectedScope, cfg.Scopes); idx >= 0 {
			if ffi.GetInt(seg, sel("selectedSegment")) != idx {
				ts.syncing = true
				ffi.SendInt(seg, sel("setSelectedSegment:"), idx)
				ts.syncing = false
			}
		}
	}
	ts.applied = cloneScreenSearch(cfg)
}

func (s *surface) createWindowToolbarSearch(withScopes bool) *windowToolbarSearch {
	searchClass := apple.Class("NSSearchToolbarItem")
	if searchClass == 0 {
		return nil
	}
	ensureToolbarSearchClass()
	deleg := ffi.GetID(objc.ID(classToolbarSearchDeleg), selNew)
	searchItem := ffi.GetIDOfID(ffi.GetID(objc.ID(searchClass), selAlloc), sel("initWithItemIdentifier:"), apple.NSString(toolbarSearchItemID))
	field := ffi.GetID(searchItem, sel("searchField"))
	ffi.SendID(field, sel("setDelegate:"), deleg)
	ffi.SendBool(field, sel("setSendsSearchStringImmediately:"), true)
	ffi.SendBool(field, sel("setSendsWholeSearchString:"), false)

	seg := ffi.GetIDOfRect(ffi.GetID(objc.ID(apple.Class("NSSegmentedControl")), selAlloc), sel("initWithFrame:"), apple.Rect(0, 0, 120, 24))
	const selectOne = 0
	ffi.SendInt(seg, sel("setTrackingMode:"), selectOne)
	ffi.SendID(seg, sel("setTarget:"), deleg)
	ffi.SendSel(seg, sel("setAction:"), selToolbarScopeChanged)
	scopeItem := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSToolbarItem")), selAlloc), sel("initWithItemIdentifier:"), apple.NSString(toolbarScopesItemID))
	ffi.SendID(scopeItem, sel("setView:"), seg)

	ts := &windowToolbarSearch{
		delegate:     deleg,
		searchItem:   searchItem,
		searchField:  field,
		scopeItem:    scopeItem,
		scopeControl: seg,
		hasScopeItem: withScopes,
	}
	s.toolbarSearch = ts
	toolbarSearchByDelegate[deleg] = s
	toolbarSearchByField[field] = s

	tb := ffi.GetIDOfID(ffi.GetID(objc.ID(apple.Class("NSToolbar")), selAlloc), sel("initWithIdentifier:"), apple.NSString(toolbarIdentifier))
	const displayModeIconOnly = 2
	ffi.SendInt(tb, sel("setDisplayMode:"), displayModeIconOnly)
	ffi.SendBool(tb, sel("setAllowsUserCustomization:"), false)
	ffi.SendBool(tb, sel("setAutosavesConfiguration:"), false)
	ffi.SendID(tb, sel("setDelegate:"), deleg)
	ts.toolbar = tb

	ffi.SendID(s.window, sel("setToolbar:"), tb)
	if ffi.GetBoolOfUintptr(s.window, sel("respondsToSelector:"), uintptr(sel("setToolbarStyle:"))) {
		const toolbarStyleUnified = 3
		ffi.SendInt(s.window, sel("setToolbarStyle:"), toolbarStyleUnified)
	}
	return ts
}

// clearWindowSearch detaches and releases the window's NSToolbar search state.
func (s *surface) clearWindowSearch() {
	ts := s.toolbarSearch
	if ts == nil {
		return
	}
	s.toolbarSearch = nil
	if s.window != 0 {
		ffi.SendID(s.window, sel("setToolbar:"), objc.ID(0))
	}
	if ts.searchField != 0 {
		delete(toolbarSearchByField, ts.searchField)
		ffi.SendID(ts.searchField, sel("setDelegate:"), objc.ID(0))
	}
	if ts.scopeControl != 0 {
		ffi.SendID(ts.scopeControl, sel("setTarget:"), objc.ID(0))
		ffi.Send(ts.scopeControl, selRelease)
	}
	if ts.scopeItem != 0 {
		ffi.Send(ts.scopeItem, selRelease)
	}
	if ts.searchItem != 0 {
		ffi.Send(ts.searchItem, selRelease)
	}
	if ts.toolbar != 0 {
		ffi.SendID(ts.toolbar, sel("setDelegate:"), objc.ID(0))
		ffi.Send(ts.toolbar, selRelease)
	}
	if ts.delegate != 0 {
		delete(toolbarSearchByDelegate, ts.delegate)
		ffi.Send(ts.delegate, selRelease)
	}
}
