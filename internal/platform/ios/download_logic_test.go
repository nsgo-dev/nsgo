package ios

import "testing"

func TestEmbeddedDownloadIdentifier(t *testing.T) {
	for _, tc := range []struct {
		name     string
		bundleID string
		appID    string
		want     string
	}{
		{"prefers host bundle ID", "com.example.host", "com.example.embedded", "com.example.host"},
		{"trims host bundle ID", "  com.example.host  ", "com.example.embedded", "com.example.host"},
		{"falls back to app ID when unbundled", "", "com.example.embedded", "com.example.embedded"},
		{"falls back to app ID when bundle ID whitespace", "   ", " com.example.embedded ", "com.example.embedded"},
		{"falls back to default when both empty", "", "", "dev.nsgo.embedded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := embeddedDownloadIdentifier(tc.bundleID, tc.appID); got != tc.want {
				t.Fatalf("embeddedDownloadIdentifier(%q, %q) = %q, want %q", tc.bundleID, tc.appID, got, tc.want)
			}
		})
	}
}
