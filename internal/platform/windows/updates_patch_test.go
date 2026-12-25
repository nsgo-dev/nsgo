//go:build windows && !nsgo_steam && !nsgo_noupdates

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

// A patch applies only to the portable executable the update replaces, as the files the setup installed are no package.
func TestPatchBaseIsThePortableExecutableTheUpdateReplaces(t *testing.T) {
	old := winUpdateConfig
	t.Cleanup(func() { winUpdateConfig = old })
	portable := driver.UpdateOrigin{Kind: driver.UpdateOriginPortable, Path: `C:\Tools\Hello.exe`, Writable: true}
	for _, tc := range []struct {
		name   string
		origin driver.UpdateOrigin
		action driver.UpdateAction
		want   string
	}{
		{"portable", portable, driver.UpdateActionReplace, portable.Path},
		{"read-only portable", portable, driver.UpdateActionPage, ""},
		{"setup", driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: driver.SetupManager, Path: `C:\Users\me\AppData\Local\Programs\Hello\Hello.exe`}, driver.UpdateActionPackage, ""},
	} {
		winUpdateConfig = updates.Config{Origin: tc.origin, Action: tc.action, PageOnly: tc.action == driver.UpdateActionPage}
		if got := windowsPatchBase(driver.Update{}); got != tc.want {
			t.Errorf("%s: base %q, want %q", tc.name, got, tc.want)
		}
	}
}
