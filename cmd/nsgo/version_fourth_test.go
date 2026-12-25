package main

import (
	"strings"
	"testing"
)

// A build says when Android's version code or the MSIX version leaves out the fourth number of the version (#5367).
func TestWarnFourthVersionNumber(t *testing.T) {
	const android, msix = "Android's versionCode", "the MSIX version"
	for _, test := range []struct {
		name, version, channel string
		build                  int
		targets                []string
		want                   []string
	}{
		{"android", "0.1.0.1", channelDirect, 0, []string{"android_arm64"}, []string{android}},
		{"android prerelease", "1.2.3.4-beta.1", channelDirect, 0, []string{"android_arm64"}, []string{android}},
		{"android with a build number", "0.1.0.1", channelDirect, 7, []string{"android_arm64"}, nil},
		{"three numbers", "1.2.3", channelStore, 0, []string{"android_arm64", "windows_x64"}, nil},
		{"three numbers and a prerelease", "1.2.3-beta.4", channelStore, 0, []string{"android_arm64", "windows_x64"}, nil},
		{"fourth number 0", "1.2.3.0", channelStore, 0, []string{"android_arm64", "windows_x64"}, nil},
		{"msix", "0.1.0.1", channelStore, 7, []string{"windows_x64"}, []string{msix}},
		{"windows installer", "0.1.0.1", channelDirect, 0, []string{"windows_x64"}, nil},
		{"other targets", "0.1.0.1", channelStore, 0, []string{"macos_arm64", "linux_x64"}, nil},
		{"both", "0.1.0.1", channelStore, 0, []string{"windows_x64", "android_arm64"}, []string{android, msix}},
	} {
		t.Run(test.name, func(t *testing.T) {
			p := &project{Version: test.version, BuildNumber: test.build}
			p.Updates.Channel = test.channel
			got := captureStderr(t, func() { warnFourthVersionNumber(t.Context(), p, test.targets) })
			if strings.Count(got, "warn") != len(test.want) {
				t.Errorf("printed %q, want %d warnings", got, len(test.want))
			}
			for _, want := range test.want {
				if !strings.Contains(got, want) {
					t.Errorf("printed %q, want %q", got, want)
				}
			}
		})
	}
}
