//go:build darwin

package apple

import "testing"

// TestBundleNameReadsTheBundleOncePerLanguage keeps the menu bar's
// titles, which each ask for the app's name, from reading the bundle's
// InfoPlist.strings again.
func TestBundleNameReadsTheBundleOncePerLanguage(t *testing.T) {
	read := map[string]int{}
	was := readBundleName
	readBundleName = func(lang string) string {
		read[lang]++
		return "Gallery " + lang
	}
	t.Cleanup(func() {
		readBundleName = was
		bundleNames.Clear()
	})
	bundleNames.Clear()
	for range 3 {
		if got := BundleName("fr"); got != "Gallery fr" {
			t.Fatalf(`BundleName("fr") = %q`, got)
		}
	}
	if got := BundleName("de"); got != "Gallery de" {
		t.Fatalf(`BundleName("de") = %q`, got)
	}
	if read["fr"] != 1 || read["de"] != 1 {
		t.Fatalf("bundle read %v times by language, want once each", read)
	}
	if got := BundleName(""); got != "" || len(read) != 2 {
		t.Fatalf(`BundleName("") = %q after reading %v, want "" and no read`, got, read)
	}
}
