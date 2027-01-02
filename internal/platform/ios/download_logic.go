package ios

import "strings"

// embeddedDownloadIdentifier returns the reverse-DNS prefix for an embedded
// Apple host's background URLSession identifiers. It prefers the host app's
// bundle identifier, falling back to the embedded app's ID and a stable default
// when running outside a bundle.
func embeddedDownloadIdentifier(bundleID, appID string) string {
	if id := strings.TrimSpace(bundleID); id != "" {
		return id
	}
	if id := strings.TrimSpace(appID); id != "" {
		return id
	}
	return "dev.nsgo.embedded"
}
