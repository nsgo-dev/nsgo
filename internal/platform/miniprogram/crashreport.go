//go:build js && wasm

package miniprogram

import (
	"errors"
	"os"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// mpStorageCrashKV implements driver.CrashReportKV over the mini program's
// normalized synchronous storage API (api.js adapts WeChat, QQ, Douyin and
// Alipay to the same getStorageInfoSync/getStorageSync/setStorageSync/
// removeStorageSync surface). All js.Error and *js.ValueError exceptions are
// caught and returned as Go errors.
type mpStorageCrashKV struct {
	api js.Value
}

func (k mpStorageCrashKV) Keys() (keys []string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = storagePanicError("crash keys", r)
			keys = nil
		}
	}()
	if !k.api.Truthy() || k.api.Get("getStorageInfoSync").Type() != js.TypeFunction {
		return nil, errors.New("miniprogram storage crash keys: host API unavailable")
	}
	info := k.api.Call("getStorageInfoSync")
	if !info.Truthy() {
		return nil, errors.New("miniprogram storage crash keys: getStorageInfoSync returned empty")
	}
	list := info.Get("keys")
	if !list.Truthy() {
		return nil, nil
	}
	n := list.Length()
	keys = make([]string, 0, n)
	for i := range n {
		v := list.Index(i)
		if v.Type() == js.TypeString {
			keys = append(keys, v.String())
		}
	}
	return keys, nil
}

func (k mpStorageCrashKV) Get(key string) (value string, ok bool, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = storagePanicError("crash read", r)
			value, ok = "", false
		}
	}()
	if !k.api.Truthy() || k.api.Get("getStorageSync").Type() != js.TypeFunction {
		return "", false, errors.New("miniprogram storage crash read: host API unavailable")
	}
	v := k.api.Call("getStorageSync", key)
	if v.Type() != js.TypeString || v.String() == "" {
		return "", false, nil
	}
	return v.String(), true, nil
}

func (k mpStorageCrashKV) Set(key, value string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = storagePanicError("crash write", r)
		}
	}()
	if !k.api.Truthy() || k.api.Get("setStorageSync").Type() != js.TypeFunction {
		return errors.New("miniprogram storage crash write: host API unavailable")
	}
	k.api.Call("setStorageSync", key, value)
	return nil
}

func (k mpStorageCrashKV) Remove(key string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = storagePanicError("crash remove", r)
		}
	}()
	if !k.api.Truthy() || k.api.Get("removeStorageSync").Type() != js.TypeFunction {
		return errors.New("miniprogram storage crash remove: host API unavailable")
	}
	k.api.Call("removeStorageSync", key)
	return nil
}

func newCrashReportStore(api js.Value, id, launchID string) *driver.KVCrashReportStore {
	return driver.NewKVCrashReportStore(mpStorageCrashKV{api: api}, id, launchID)
}

func crashLaunchFromEnv() string {
	return os.Getenv("NSGO_CRASH_LAUNCH")
}
