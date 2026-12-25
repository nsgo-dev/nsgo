package driver

// Live Updates are how Android shows package widget's Live Activities, as
// notifications the Android runtime posts. The package reaches the
// runtime outside any surface, as an activity outlives the app's views:
// its messages, JSON, wait here until the backend connects, and the
// runtime's reports wait for the package's handler.
var liveUpdates serviceBridge

// SendLiveUpdate sends package widget's msg to the Android runtime, once
// the backend has connected.
func SendLiveUpdate(msg []byte) {
	liveUpdates.commands.push(msg)
}

// ConnectLiveUpdates is the Android backend's: send carries package
// widget's messages to the runtime, those that waited first.
func ConnectLiveUpdates(send func([]byte)) {
	liveUpdates.commands.set(send)
}

// HearLiveUpdates is package widget's: fn hears the runtime's reports,
// those that waited first.
func HearLiveUpdates(fn func([]byte)) {
	liveUpdates.reports.set(fn)
}

// ReportLiveUpdate is the Android backend's: it hands package widget a
// report of the runtime.
func ReportLiveUpdate(report []byte) {
	liveUpdates.reports.push(report)
}
