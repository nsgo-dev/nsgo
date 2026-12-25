//go:build darwin && !ios

package macos

import (
	"strings"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func makeTestCFDictionary(t *testing.T, entries map[string]any) uintptr {
	t.Helper()
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY)
	if err != nil {
		t.Fatalf("dlopen CoreFoundation: %v", err)
	}
	var (
		cfDictCreate   func(alloc uintptr, keys, vals *uintptr, n int, keyCB, valCB uintptr) uintptr
		cfNumberCreate func(alloc uintptr, kind int, val unsafe.Pointer) uintptr
	)
	purego.RegisterLibFunc(&cfDictCreate, cf, "CFDictionaryCreate")
	purego.RegisterLibFunc(&cfNumberCreate, cf, "CFNumberCreate")
	keyCB, err := purego.Dlsym(cf, "kCFTypeDictionaryKeyCallBacks")
	if err != nil {
		t.Fatalf("kCFTypeDictionaryKeyCallBacks: %v", err)
	}
	valCB, err := purego.Dlsym(cf, "kCFTypeDictionaryValueCallBacks")
	if err != nil {
		t.Fatalf("kCFTypeDictionaryValueCallBacks: %v", err)
	}
	cfTrue := uintptr(apple.Global("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", "kCFBooleanTrue"))
	cfFalse := uintptr(apple.Global("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", "kCFBooleanFalse"))
	if cfTrue == 0 || cfFalse == 0 {
		t.Fatal("missing CoreFoundation boolean constants")
	}

	var keys, vals, owned []uintptr
	for k, v := range entries {
		ck := apple.CFString(k)
		owned = append(owned, ck)
		var cv uintptr
		switch v := v.(type) {
		case bool:
			if v {
				cv = cfTrue
			} else {
				cv = cfFalse
			}
		case int64:
			const sint64Type = 4 // kCFNumberSInt64Type
			val := v
			cv = cfNumberCreate(0, sint64Type, unsafe.Pointer(&val))
			owned = append(owned, cv)
		case string:
			cv = apple.CFString(v)
			owned = append(owned, cv)
		default:
			t.Fatalf("unsupported test dictionary value type %T", v)
		}
		keys = append(keys, ck)
		vals = append(vals, cv)
	}
	var dict uintptr
	if len(keys) == 0 {
		dict = cfDictCreate(0, nil, nil, 0, keyCB, valCB)
	} else {
		dict = cfDictCreate(0, &keys[0], &vals[0], len(keys), keyCB, valCB)
	}
	for _, ref := range owned {
		apple.Release(ref)
	}
	if dict == 0 {
		t.Fatal("CFDictionaryCreate returned 0")
	}
	return dict
}

func TestClassifyGUISessionDict(t *testing.T) {
	if got := classifyGUISessionDict(0); got != guiSessionUnknown {
		t.Fatalf("classifyGUISessionDict(0) = %q, want %q", got, guiSessionUnknown)
	}

	cases := []struct {
		name    string
		entries map[string]any
		want    guiSessionLockState
	}{
		{
			name:    "locked_bool_true",
			entries: map[string]any{"CGSSessionScreenIsLocked": true},
			want:    guiSessionLocked,
		},
		{
			name:    "unlocked_bool_false",
			entries: map[string]any{"CGSSessionScreenIsLocked": false},
			want:    guiSessionUnlocked,
		},
		{
			name:    "locked_number_one",
			entries: map[string]any{"CGSSessionScreenIsLocked": int64(1)},
			want:    guiSessionLocked,
		},
		{
			name:    "unlocked_number_zero",
			entries: map[string]any{"CGSSessionScreenIsLocked": int64(0)},
			want:    guiSessionUnlocked,
		},
		{
			name:    "invalid_lock_value_type",
			entries: map[string]any{"CGSSessionScreenIsLocked": "true"},
			want:    guiSessionUnknown,
		},
		{
			name: "unlocked_console_without_lock_key",
			entries: map[string]any{
				"kCGSSessionOnConsoleKey": true,
				"kCGSessionLoginDoneKey":  true,
			},
			want: guiSessionUnlocked,
		},
		{
			name: "off_console_without_lock_key",
			entries: map[string]any{
				"kCGSSessionOnConsoleKey": false,
			},
			want: guiSessionUnknown,
		},
		{
			name:    "empty_dict",
			entries: map[string]any{},
			want:    guiSessionUnknown,
		},
		{
			name: "locked_ignores_user_identifiers",
			entries: map[string]any{
				"CGSSessionScreenIsLocked": true,
				"kCGSSessionUserNameKey":   "alice-private-user",
				"kCGSSessionUserIDKey":     int64(501),
				"kCGSSessionOnConsoleKey":  true,
			},
			want: guiSessionLocked,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dict := makeTestCFDictionary(t, tc.entries)
			defer apple.Release(dict)
			got := classifyGUISessionDict(dict)
			if got != tc.want {
				t.Fatalf("classifyGUISessionDict(%s) = %q, want %q", tc.name, got, tc.want)
			}
			diag := formatGUISessionDiagnostic(got)
			for _, forbidden := range []string{"alice-private-user", "501", "UserName", "UserID"} {
				if strings.Contains(diag, forbidden) {
					t.Fatalf("diagnostic %q leaked sensitive string %q", diag, forbidden)
				}
			}
		})
	}
}

func TestFormatGUISessionDiagnostic(t *testing.T) {
	cases := []struct {
		state guiSessionLockState
		want  string
	}{
		{guiSessionLocked, "macos GUI session: locked (WindowServer may not deliver native input while locked)"},
		{guiSessionUnlocked, "macos GUI session: unlocked"},
		{guiSessionUnknown, "macos GUI session: unknown"},
		{"", "macos GUI session: unknown"},
	}
	for _, tc := range cases {
		if got := formatGUISessionDiagnostic(tc.state); got != tc.want {
			t.Errorf("formatGUISessionDiagnostic(%q) = %q, want %q", tc.state, got, tc.want)
		}
	}
}

func TestQueryGUISessionLockState(t *testing.T) {
	got := queryGUISessionLockState()
	switch got {
	case guiSessionLocked, guiSessionUnlocked, guiSessionUnknown:
	default:
		t.Fatalf("queryGUISessionLockState() = %q, want locked/unlocked/unknown", got)
	}
}
