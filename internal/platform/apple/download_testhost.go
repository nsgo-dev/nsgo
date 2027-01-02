//go:build darwin && nsgotest

package apple

import (
	"maps"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// SnapshotDownloadsForTest isolates the process-wide Apple download manager for
// a test. Call on the main thread; the returned restore function must also run
// on the main thread.
func SnapshotDownloadsForTest() (restore func()) {
	previous := configuredDownloads
	configuredDownloads = nil
	driver.ConnectDownloads(nil)
	return func() {
		if current := configuredDownloads; current != nil && current != previous {
			for _, host := range current.hosts {
				if host.session != 0 {
					host.session.Send(sel("invalidateAndCancel"))
					host.session.Send(sel("release"))
					host.session = 0
				}
				if host.delegate != 0 {
					delete(downloadDelegates, host.delegate)
					host.delegate.Send(sel("release"))
					host.delegate = 0
				}
				for _, completion := range host.completions {
					completion.Send(sel("release"))
				}
				host.completions = nil
			}
		}
		configuredDownloads = previous
		if previous != nil {
			driver.ConnectDownloads(func(command driver.DownloadCommand) error {
				command.Headers = maps.Clone(command.Headers)
				OnMain(func() { previous.command(command) })
				return nil
			})
		} else {
			driver.ConnectDownloads(nil)
		}
	}
}

// DownloadConfigForTest reports the active download manager's journal
// directory, session identifier prefix and background mode. Call on the main
// thread.
func DownloadConfigForTest() (directory, identifier string, background bool) {
	if configuredDownloads == nil {
		return "", "", false
	}
	return configuredDownloads.directory, configuredDownloads.identifier, configuredDownloads.background
}

// FinishDownloadEventsForTest simulates UIKit delivering
// URLSessionDidFinishEventsForBackgroundURLSession: for policy on the active
// download manager. Call on the main thread.
func FinishDownloadEventsForTest(policy string) {
	if configuredDownloads == nil {
		return
	}
	if host := configuredDownloads.hosts[policy]; host != nil {
		host.finishedEvents = true
		host.finishEvents()
	}
}
