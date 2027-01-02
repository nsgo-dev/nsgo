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

func TestMiniProgramDisplaySnapshot(t *testing.T) {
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
	got, err := vm.RunString(`(() => {
const a = module.exports.device({
  getWindowInfo: () => ({ windowWidth: 390, windowHeight: 756, screenWidth: 390, screenHeight: 844, pixelRatio: 3, refreshRate: 120 }),
  getAppBaseInfo: () => ({ theme: 'light', language: 'en_US' }),
  getDeviceInfo: () => ({ platform: 'ios', system: 'iOS 18.0', maxRefreshRate: 120 }),
});
const b = module.exports.device({
  getWindowInfo: () => ({ windowWidth: 360, windowHeight: 700, screenWidth: 360, screenHeight: 780, pixelRatio: 2 }),
  getAppBaseInfo: () => ({ theme: 'dark', language: 'zh_CN' }),
  getDeviceInfo: () => ({ platform: 'android', system: 'Android 14', screenRefreshRate: 90 }),
});
const c = module.exports.device({
  getSystemInfoSync: () => ({ windowWidth: 375, windowHeight: 667, pixelRatio: 2, platform: 'ios', system: 'iOS 17' }),
});
return [
  a.screenWidth, a.screenHeight, a.refreshRate, a.maxRefreshRate,
  b.screenWidth, b.screenHeight, b.refreshRate, b.maxRefreshRate || 0,
  c.screenWidth, c.screenHeight, c.refreshRate || 0,
].join(',');
})()`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "390,844,120,120,360,780,90,0,375,667,0"; got.String() != want {
		t.Fatalf("device display snapshot = %q, want %q", got.String(), want)
	}
}
