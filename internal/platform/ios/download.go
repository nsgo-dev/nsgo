//go:build ios && !tvos && !nsgo_nodownloads

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// Reconnect before UIKit delivers a completed background session's events, including a launch that has no scene and never starts the UI engine.
func configureDownloads() {
	if runner == nil {
		return
	}
	data, _, _ := appDirs(runner.id, runner.host.DataDir)
	apple.ConfigureDownloads(data, runner.id, true)
}

// configureEmbeddedDownloads connects the process-wide background transfer host
// for embedded Apple hosts (NSGoView). It is idempotent so mounting additional
// views or forwarding background-session events never replaces an active
// session or resets in-flight download subscriptions.
func configureEmbeddedDownloads(hostData string) {
	if apple.DownloadsConfigured() {
		return
	}
	data, _, _ := appDirs(embedOpts.ID, hostData)
	if data == "" {
		return
	}
	id := embeddedDownloadIdentifier(apple.MainBundleIdentifier(), embedOpts.ID)
	apple.ConfigureDownloads(data, id, true)
}

func handleDownloadEvents(identifier, completion objc.ID) bool {
	return apple.HandleDownloadEvents(apple.GoString(identifier), completion)
}

func handleEmbeddedDownloadEvents(identifier, completion objc.ID) bool {
	if identifier == 0 {
		return false
	}
	if embedApp != nil {
		configureEmbeddedDownloads("")
	}
	return handleDownloadEvents(identifier, completion)
}
