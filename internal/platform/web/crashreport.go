//go:build js && wasm

package web

import (
	"fmt"
	"os"
	"strings"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webstorage"
)

// localStorageCrashKV implements driver.CrashReportKV over browser localStorage
// (or an injected Storage-compatible js.Value in tests). All js.Error and
// *js.ValueError exceptions (QuotaExceededError, SecurityError, disabled
// storage) are caught and returned as Go errors.
type localStorageCrashKV struct {
	area js.Value // optional override for tests; zero uses globalThis.localStorage
}

func (k localStorageCrashKV) storage() (js.Value, error) {
	if !k.area.IsUndefined() {
		if !k.area.Truthy() {
			return k.area, fmt.Errorf("localStorage is unavailable")
		}
		return k.area, nil
	}
	ls := webstorage.Global("localStorage")
	if !ls.Truthy() {
		return ls, fmt.Errorf("localStorage is unavailable")
	}
	return ls, nil
}

func catchCrashJS(op string, err *error) {
	if r := recover(); r != nil {
		switch e := r.(type) {
		case js.Error:
			*err = fmt.Errorf("%s: %s", op, e.Value.Call("toString").String())
		case *js.ValueError:
			*err = fmt.Errorf("%s: %w", op, e)
		default:
			panic(r)
		}
	}
}

func (k localStorageCrashKV) Keys() (keys []string, err error) {
	defer catchCrashJS("localStorage crash keys", &err)
	ls, err := k.storage()
	if err != nil {
		return nil, err
	}
	// Use Reflect.get so a throwing length getter (e.g. restricted storage)
	// surfaces as a catchable js.Error instead of an uncaught JS exception.
	n := js.Global().Get("Reflect").Call("get", ls, "length").Int()
	keys = make([]string, 0, n)
	for i := range n {
		v := ls.Call("key", i)
		if v.Type() == js.TypeString {
			keys = append(keys, v.String())
		}
	}
	return keys, nil
}

func (k localStorageCrashKV) Get(key string) (value string, ok bool, err error) {
	defer catchCrashJS("localStorage crash read", &err)
	ls, err := k.storage()
	if err != nil {
		return "", false, err
	}
	v := ls.Call("getItem", key)
	if v.IsNull() || v.IsUndefined() {
		return "", false, nil
	}
	return v.String(), true, nil
}

func (k localStorageCrashKV) Set(key, value string) (err error) {
	defer catchCrashJS("localStorage crash write", &err)
	ls, err := k.storage()
	if err != nil {
		return err
	}
	ls.Call("setItem", key, value)
	return nil
}

func (k localStorageCrashKV) Remove(key string) (err error) {
	defer catchCrashJS("localStorage crash remove", &err)
	ls, err := k.storage()
	if err != nil {
		return err
	}
	ls.Call("removeItem", key)
	return nil
}

func newCrashReportStore(id, launchID string) *driver.KVCrashReportStore {
	return driver.NewKVCrashReportStore(localStorageCrashKV{}, webstorage.AppID(id), launchID)
}

func newCrashReportStoreWithStorage(area js.Value, id, launchID string) *driver.KVCrashReportStore {
	return driver.NewKVCrashReportStore(localStorageCrashKV{area: area}, webstorage.AppID(id), launchID)
}

func crashLaunchFromEnv() string {
	return os.Getenv("NSGO_CRASH_LAUNCH")
}

// installCrashListeners hooks window error and unhandledrejection events to
// persist JS crash reports when running a standalone release without nsgo.js
// managing those listeners. Returns a cleanup function that detaches them.
func installCrashListeners(store *driver.KVCrashReportStore, version, build string) func() {
	g := js.Global()
	if store == nil || g.Get("addEventListener").Type() != js.TypeFunction {
		return func() {}
	}
	onError := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		if trace := formatWebErrorEvent(args[0]); trace != "" {
			_ = store.Record("web", version, build, "js", trace)
		}
		return nil
	})
	onRejection := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		if trace := formatWebRejectionEvent(args[0]); trace != "" {
			_ = store.Record("web", version, build, "js", trace)
		}
		return nil
	})
	g.Call("addEventListener", "error", onError)
	g.Call("addEventListener", "unhandledrejection", onRejection)
	return func() {
		if g.Get("removeEventListener").Type() == js.TypeFunction {
			g.Call("removeEventListener", "error", onError)
			g.Call("removeEventListener", "unhandledrejection", onRejection)
		}
		onError.Release()
		onRejection.Release()
	}
}

func formatWebErrorEvent(ev js.Value) string {
	if !ev.Truthy() {
		return ""
	}
	if errVal := ev.Get("error"); errVal.Truthy() {
		if s := formatJSReason(errVal); s != "" {
			return s
		}
	}
	msg := ""
	if m := ev.Get("message"); m.Type() == js.TypeString {
		msg = strings.TrimSpace(m.String())
	}
	file := ""
	if f := ev.Get("filename"); f.Type() == js.TypeString {
		file = f.String()
	}
	line := 0
	if l := ev.Get("lineno"); l.Type() == js.TypeNumber {
		line = l.Int()
	}
	col := 0
	if c := ev.Get("colno"); c.Type() == js.TypeNumber {
		col = c.Int()
	}
	if msg == "" && file == "" {
		return ""
	}
	if file != "" {
		if line > 0 {
			return fmt.Sprintf("%s\n    at %s:%d:%d", msg, file, line, col)
		}
		return fmt.Sprintf("%s\n    at %s", msg, file)
	}
	return msg
}

func formatWebRejectionEvent(ev js.Value) string {
	if !ev.Truthy() {
		return ""
	}
	reason := formatJSReason(ev.Get("reason"))
	if reason == "" {
		return "Unhandled promise rejection"
	}
	return "Unhandled promise rejection: " + reason
}

func formatJSReason(v js.Value) string {
	switch v.Type() {
	case js.TypeUndefined, js.TypeNull:
		return ""
	case js.TypeString:
		return strings.TrimSpace(v.String())
	case js.TypeObject:
		if st := v.Get("stack"); st.Type() == js.TypeString && strings.TrimSpace(st.String()) != "" {
			return strings.TrimSpace(st.String())
		}
		name := ""
		if n := v.Get("name"); n.Type() == js.TypeString {
			name = n.String()
		}
		msg := ""
		if m := v.Get("message"); m.Type() == js.TypeString {
			msg = m.String()
		}
		if name != "" && msg != "" {
			return name + ": " + msg
		}
		if msg != "" {
			return msg
		}
	}
	return strings.TrimSpace(js.Global().Get("String").Invoke(v).String())
}
