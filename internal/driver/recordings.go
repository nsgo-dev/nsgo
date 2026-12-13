package driver

import "sync"

// Recordings are how package microphone records where the system's audio API is not the Go process's own, on Android, whose Java runtime owns AudioRecord and the foreground service a recording runs in. The package reaches the recorder outside any surface, as a recording belongs to the process rather than to a view: its messages, JSON, wait here until the recorder connects, and the recorder's reports wait for the package's handler. nsgotest's fake microphone connects as the recorder too, one app's at a time, as the channel is one per process.
var recordings struct {
	serviceBridge
	sync.Mutex
	dir string
}

// SetRecordingsDir sets the app's recordings directory (DataDir/recordings),
// which package microphone uses for local WAV recordings on macOS, iOS,
// Windows and Linux.
func SetRecordingsDir(dir string) {
	recordings.Lock()
	recordings.dir = dir
	recordings.Unlock()
}

// RecordingsDir returns the app's recordings directory, or "" if no engine
// has configured one.
func RecordingsDir() string {
	recordings.Lock()
	defer recordings.Unlock()
	return recordings.dir
}

// SendRecording sends package microphone's msg to the recorder, once one has connected.
func SendRecording(msg []byte) {
	recordings.commands.push(msg)
}

// ConnectRecordings is the recorder's, the Android backend's or nsgotest's fake microphone's: send carries package microphone's messages, those that waited first. A nil send disconnects the recorder, and messages wait for the next.
func ConnectRecordings(send func([]byte)) {
	recordings.commands.set(send)
}

// RecordingsConnected says whether a recorder is connected.
func RecordingsConnected() bool {
	return recordings.commands.connected()
}

// HearRecordings is package microphone's: fn hears the recorder's reports, those that waited first. It must not hold up the goroutine delivering them.
func HearRecordings(fn func([]byte)) {
	recordings.reports.set(fn)
}

// ReportRecording is the recorder's: it hands package microphone a report.
func ReportRecording(report []byte) {
	recordings.reports.push(report)
}
