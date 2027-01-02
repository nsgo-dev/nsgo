//go:build darwin && !ios

package macos

import (
	"bytes"
	"image/png"
	"os"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestEnclosingAppBundle(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"/System/Library/CoreServices/Finder.app", "/System/Library/CoreServices/Finder.app"},
		{"/System/Library/CoreServices/Finder.app/Contents/MacOS/Finder", "/System/Library/CoreServices/Finder.app"},
		{"/Applications/Foo.App/Contents/Helpers/Helper", "/Applications/Foo.App"},
		{"/usr/bin/env", ""},
	}
	for _, tc := range cases {
		if got := enclosingAppBundle(tc.in); got != tc.want {
			t.Errorf("enclosingAppBundle(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestReadAppIconFinderAndExecutable(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	onMain(func() {
		loadAppKit()
		apple.WithPool(func() {
			for _, id := range []string{"com.apple.finder", exe} {
				data, errCode := readAppIconSync(id)
				if errCode != "" {
					t.Fatalf("readAppIconSync(%q) errCode = %q", id, errCode)
				}
				if driver.SniffImage(data) != "image/png" {
					t.Fatalf("readAppIconSync(%q) sniffed %q, want image/png", id, driver.SniffImage(data))
				}
				img, err := png.Decode(bytes.NewReader(data))
				if err != nil {
					t.Fatalf("readAppIconSync(%q) png.Decode: %v", id, err)
				}
				b := img.Bounds()
				if b.Dx() <= 0 || b.Dy() <= 0 {
					t.Fatalf("readAppIconSync(%q) bounds = %v, want non-empty", id, b)
				}
				if max(b.Dx(), b.Dy()) > driver.DefaultAppIconSize*2 {
					t.Errorf("readAppIconSync(%q) size = %dx%d, exceeds 2x DefaultAppIconSize", id, b.Dx(), b.Dy())
				}
			}

			for _, missing := range []string{
				"",
				"com.nsgo.definitely-missing-app-6506",
				"/nonexistent/path/to/missing.app",
			} {
				data, errCode := readAppIconSync(missing)
				if errCode != driver.AppIconNotFound || len(data) != 0 {
					t.Errorf("readAppIconSync(%q) = (%d bytes, %q), want (0, %q)", missing, len(data), errCode, driver.AppIconNotFound)
				}
			}
		})
	})
}
