//go:build darwin && !ios

package apple

import "github.com/ebitengine/purego/objc"

const speechIsIOS = false

// holdSpeechSession does nothing on macOS, whose input needs no session.
func holdSpeechSession() (leave func(), err error) { return func() {}, nil }

// observeSpeechCapture does nothing on macOS.
func observeSpeechCapture(objc.ID, func()) func() { return func() {} }

// markSpeechInterrupted does nothing on macOS.
func markSpeechInterrupted() {}
