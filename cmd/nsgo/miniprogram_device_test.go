package main

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

// TestMiniProgramDeviceModel exercises the actual runtime's modern and
// legacy host APIs, including models that already contain their brand.
func TestMiniProgramDeviceModel(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		for _, tc := range []struct{ brand, model, want string }{
			{"Google", "Pixel 8", "Google Pixel 8"},
			{"Apple", "iPhone 15 Pro", "Apple iPhone 15 Pro"},
			{"HUAWEI", "HUAWEI Mate 80", "HUAWEI Mate 80"},
			{" Samsung ", " samsung SM-S9280 ", "samsung SM-S9280"},
			{"", "Phone", "Phone"},
			{"Google", "", ""},
			{"", "", ""},
		} {
			t.Run(fmt.Sprintf("legacy=%v/%s/%s", legacy, tc.brand, tc.model), func(t *testing.T) {
				vm := jsvm.New()
				vm.Set("module", vm.NewObject())
				vm.Set("require", func(string) jsvm.Value { return vm.NewObject() })
				src, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/runtime.js")
				if err != nil {
					t.Fatal(err)
				}
				if _, err := vm.RunString(string(src)); err != nil {
					t.Fatal(err)
				}
				api := fmt.Sprintf(`(() => {
const info = {brand: %q, model: %q, windowWidth: 300, windowHeight: 500, screenHeight: 500};
const api = {getSystemInfoSync: () => info};
if (!%v) {
  api.getWindowInfo = () => info;
  api.getAppBaseInfo = () => info;
  api.getDeviceInfo = () => info;
}
return module.exports.device(api).deviceModel;
})()`, tc.brand, tc.model, legacy)
				got, err := vm.RunString(api)
				if err != nil {
					t.Fatal(err)
				}
				if got.String() != tc.want {
					t.Errorf("device model = %q, want %q", got.String(), tc.want)
				}
			})
		}
	}
}

// TestMiniProgramDisplayMetrics checks that both runtime.js (mini programs)
// and minigame.js (mini games) extract screen dimensions and refreshRate from
// getWindowInfo/getDeviceInfo and legacy getSystemInfoSync, leaving unknown or
// invalid refresh rates as 0.
func TestMiniProgramDisplayMetrics(t *testing.T) {
	loadRuntime := func(t *testing.T) (*jsvm.Runtime, jsvm.Value) {
		t.Helper()
		vm := jsvm.New()
		vm.Set("module", vm.NewObject())
		vm.Set("require", func(string) jsvm.Value { return vm.NewObject() })
		src, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/runtime.js")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := vm.RunString(string(src)); err != nil {
			t.Fatal(err)
		}
		return vm, vm.Get("module").ToObject(vm).Get("exports")
	}

	for _, legacy := range []bool{false, true} {
		for _, tc := range []struct {
			name        string
			infoJS      string
			wantScreenW float64
			wantScreenH float64
			wantRate    float64
		}{
			{
				name:        "window_refresh_rate",
				infoJS:      `{screenWidth: 390, screenHeight: 844, windowWidth: 390, windowHeight: 756, pixelRatio: 3, refreshRate: 120}`,
				wantScreenW: 390, wantScreenH: 844, wantRate: 120,
			},
			{
				name:        "no_refresh_rate",
				infoJS:      `{screenWidth: 414, screenHeight: 896, windowWidth: 414, windowHeight: 808, pixelRatio: 2}`,
				wantScreenW: 414, wantScreenH: 896, wantRate: 0,
			},
			{
				name:        "invalid_refresh_rate_and_fallback_screen",
				infoJS:      `{windowWidth: 320, windowHeight: 568, refreshRate: -1}`,
				wantScreenW: 320, wantScreenH: 568, wantRate: 0,
			},
			{
				name:        "non_numeric_refresh_rate",
				infoJS:      `{screenWidth: 375, screenHeight: 667, windowWidth: 375, windowHeight: 603, refreshRate: "120"}`,
				wantScreenW: 375, wantScreenH: 667, wantRate: 0,
			},
		} {
			t.Run(fmt.Sprintf("runtime/legacy=%v/%s", legacy, tc.name), func(t *testing.T) {
				vm, _ := loadRuntime(t)
				script := fmt.Sprintf(`(() => {
const info = %s;
const api = {getSystemInfoSync: () => info};
if (!%v) {
  api.getWindowInfo = () => info;
  api.getAppBaseInfo = () => info;
  api.getDeviceInfo = () => info;
}
return module.exports.device(api);
})()`, tc.infoJS, legacy)
				got, err := vm.RunString(script)
				if err != nil {
					t.Fatal(err)
				}
				obj := got.ToObject(vm)
				want := fmt.Sprintf("%g,%g,%g", tc.wantScreenW, tc.wantScreenH, tc.wantRate)
				gotStr := obj.Get("screenWidth").String() + "," + obj.Get("screenHeight").String() + "," + obj.Get("refreshRate").String()
				if gotStr != want {
					t.Errorf("screenWidth,screenHeight,refreshRate = %s, want %s", gotStr, want)
				}
			})
		}
	}

	// Verify minigame.js's gameDevice reports screen dimensions and refreshRate as well.
	t.Run("minigame/gameDevice", func(t *testing.T) {
		vm := jsvm.New()
		runMod := func(src string, req func(string) jsvm.Value) jsvm.Value {
			mod := vm.NewObject()
			mod.Set("exports", vm.NewObject())
			fn, err := vm.RunString("(function(module, exports, require){\n" + src + "\n})")
			if err != nil {
				t.Fatal(err)
			}
			call, ok := jsvm.AssertFunction(fn)
			if !ok {
				t.Fatal("module wrapper is not callable")
			}
			if _, err := call(jsvm.Undefined(), mod, mod.Get("exports"), vm.ToValue(req)); err != nil {
				t.Fatal(err)
			}
			return mod.Get("exports")
		}
		rtSrc, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/runtime.js")
		if err != nil {
			t.Fatal(err)
		}
		runtimeExports := runMod(string(rtSrc), func(string) jsvm.Value { return vm.NewObject() })
		mgSrc, err := minigameRuntime.ReadFile("minigame/nsgo/minigame.js")
		if err != nil {
			t.Fatal(err)
		}
		mgExports := runMod(string(mgSrc), func(name string) jsvm.Value {
			if name == "./runtime.js" {
				return runtimeExports
			}
			return vm.NewObject()
		})
		vm.Set("mg", mgExports)
		got, err := vm.RunString(`(() => {
const win = {screenWidth: 393, screenHeight: 852, windowWidth: 393, windowHeight: 852, pixelRatio: 3, refreshRate: 120};
const dev = {platform: 'ios', system: 'iOS 18.0'};
const api = {getWindowInfo: () => win, getAppBaseInfo: () => ({}), getDeviceInfo: () => dev, getSystemInfoSync: () => win};
return mg.gameDevice(api);
})()`)
		if err != nil {
			t.Fatal(err)
		}
		obj := got.ToObject(vm)
		if gotStr := obj.Get("screenWidth").String() + "," + obj.Get("screenHeight").String() + "," + obj.Get("refreshRate").String(); gotStr != "393,852,120" {
			t.Fatalf("gameDevice = %s, want 393,852,120", gotStr)
		}
		gotNoRate, err := vm.RunString(`mg.gameDevice({getSystemInfoSync: () => ({windowWidth: 360, windowHeight: 740})})`)
		if err != nil {
			t.Fatal(err)
		}
		obj2 := gotNoRate.ToObject(vm)
		if gotStr := obj2.Get("screenWidth").String() + "," + obj2.Get("screenHeight").String() + "," + obj2.Get("refreshRate").String(); gotStr != "360,740,0" {
			t.Fatalf("gameDevice fallback = %s, want 360,740,0", gotStr)
		}
	})
}
