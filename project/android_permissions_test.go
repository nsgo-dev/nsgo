package project_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/project"
	"go.yaml.in/yaml/v3"
)

func TestAndroidPermissionsYAML(t *testing.T) {
	dir := t.TempDir()
	raw := `name: BLEApp
android:
  permissions:
    - BLUETOOTH_CONNECT
    - name: BLUETOOTH_SCAN
      uses_permission_flags: neverForLocation
    - name: BLUETOOTH
      max_sdk_version: 30
    - name: BLUETOOTH_ADMIN
      max_sdk_version: 30
    - name: android.permission.ACCESS_FINE_LOCATION
      max_sdk_version: 30
  direct_permissions:
    - REQUEST_INSTALL_PACKAGES
`
	if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := project.Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := []project.AndroidPermission{
		{Name: "android.permission.BLUETOOTH_CONNECT"},
		{Name: "android.permission.BLUETOOTH_SCAN", UsesPermissionFlags: "neverForLocation"},
		{Name: "android.permission.BLUETOOTH", MaxSDKVersion: 30},
		{Name: "android.permission.BLUETOOTH_ADMIN", MaxSDKVersion: 30},
		{Name: "android.permission.ACCESS_FINE_LOCATION", MaxSDKVersion: 30},
	}
	if !slices.Equal(cfg.Android.Permissions, want) {
		t.Fatalf("Android.Permissions = %+v, want %+v", cfg.Android.Permissions, want)
	}
	wantDirect := []project.AndroidPermission{{Name: "android.permission.REQUEST_INSTALL_PACKAGES"}}
	if !slices.Equal(cfg.Android.DirectPermissions, wantDirect) {
		t.Fatalf("Android.DirectPermissions = %+v, want %+v", cfg.Android.DirectPermissions, wantDirect)
	}

	// MarshalYAML keeps plain entries as strings and structured entries as mappings.
	out, err := yaml.Marshal(cfg.Android.Permissions)
	if err != nil {
		t.Fatalf("yaml.Marshal: %v", err)
	}
	var roundTripped []project.AndroidPermission
	if err := yaml.Unmarshal(out, &roundTripped); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	if !slices.Equal(roundTripped, want) {
		t.Fatalf("roundTripped = %+v, want %+v", roundTripped, want)
	}
}

func TestAndroidPermissionsValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "unknown_key",
			yaml: "name: App\nandroid:\n  permissions:\n    - name: BLUETOOTH_SCAN\n      max_sdk: 30\n",
			want: "field max_sdk not found",
		},
		{
			name: "empty_name",
			yaml: "name: App\nandroid:\n  permissions:\n    - max_sdk_version: 30\n",
			want: "permission name is empty",
		},
		{
			name: "negative_max_sdk",
			yaml: "name: App\nandroid:\n  permissions:\n    - name: BLUETOOTH\n      max_sdk_version: -1\n",
			want: "max_sdk_version must be positive",
		},
		{
			name: "unknown_flag",
			yaml: "name: App\nandroid:\n  permissions:\n    - name: BLUETOOTH_SCAN\n      uses_permission_flags: bogusFlag\n",
			want: "unknown uses_permission_flags",
		},
		{
			name: "non_string_scalar",
			yaml: "name: App\nandroid:\n  permissions:\n    - 123\n",
			want: "must be a string or a mapping",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(tc.yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := project.Load(dir)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load err = %v, want substring %q", err, tc.want)
			}
		})
	}
}
