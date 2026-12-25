//go:build android || nsgoandroidhost

package android

import "github.com/nsgo-dev/nsgo/internal/driver"

// OpenAudioOutput opens a pull PCM output stream backed by Android's AudioTrack in the Java runtime.
func (s *surface) OpenAudioOutput(c driver.AudioOutputConfig) (driver.AudioOutput, error) {
	return s.audioOutputs.open(c)
}

// OpenAudioOutput shares the primary surface's audio outputs with overlay trees.
func (o *overlay) OpenAudioOutput(c driver.AudioOutputConfig) (driver.AudioOutput, error) {
	return o.s.OpenAudioOutput(c)
}

// AudioOutputDevices implements driver.AudioDeviceProvider from the last output device snapshot reported by Android's runtime.
func (s *surface) AudioOutputDevices() []driver.AudioOutputDevice {
	return s.getOutputDevices()
}

func (o *overlay) AudioOutputDevices() []driver.AudioOutputDevice {
	return o.s.getOutputDevices()
}

// SetAudioOutputRoute implements driver.AudioRouteController by forwarding the route request to Audio.java.
func (s *surface) SetAudioOutputRoute(route driver.AudioOutputRoute) error {
	s.Mount(&driver.MountBatch{
		Items: []driver.MountItem{{
			Kind:    driver.ItemAudio,
			Payload: &driver.AudioRequest{Command: driver.AudioSetRoute, Route: route},
		}},
	})
	return nil
}

func (o *overlay) SetAudioOutputRoute(route driver.AudioOutputRoute) error {
	return o.s.SetAudioOutputRoute(route)
}

func (s *surface) audioOutputReport(r *reader) {
	s.audioOutputs.report(r)
}

func (s *surface) closeAudioOutputs() {
	s.audioOutputs.closeAll()
}
