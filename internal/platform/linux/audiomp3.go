//go:build linux && !android

package linux

// A player that streams an MP3 from an http(s) URL has no file for mp3tag to copy, so the MP3's header changes on its way into the parser that reads it. The HTTP source, its ranges, its redirects and its buffering stay GStreamer's own.

import (
	"bytes"
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/mp3tag"
)

const (
	gstPadProbeRemove  = 2
	gstPadProbeHandled = 4
	// gstPadProbePushedBuffer is GST_PAD_PROBE_TYPE_BUFFER | GST_PAD_PROBE_TYPE_PUSH.
	gstPadProbePushedBuffer = 1<<4 | 1<<12
)

// gstPadProbeInfo is the start of GstPadProbeInfo.
type gstPadProbeInfo struct {
	kind uint32
	id   uintptr
	data uintptr
}

var mp3Streams struct {
	once                      sync.Once
	added, buffer, probeFreed uintptr

	mu   sync.Mutex
	next uintptr
	// held are the first bytes of the streams, by the key of their probe, while they are too few to hold the MP3's header.
	held map[uintptr]uintptr
}

// patchMP3Stream has every MP3 parser pipeline adds read a header it trims the encoder's delay and padding by.
func patchMP3Stream(pipeline uintptr) {
	s := &mp3Streams
	s.once.Do(func() {
		s.held = map[uintptr]uintptr{}
		s.added, s.buffer, s.probeFreed = newCallback(mp3StreamElement), newCallback(mp3StreamBuffer), newCallback(mp3StreamProbeFreed)
	})
	gSignalConnect(pipeline, "deep-element-added", s.added, 0)
}

// mp3StreamElement runs on whichever thread adds element, before any data reaches it.
func mp3StreamElement(_, _, element, _ uintptr) {
	if goString(gObjectTypeName(element)) != "GstMpegAudioParse" {
		return
	}
	pad := gstElementGetStaticPad(element, cstr("sink"))
	if pad == 0 {
		return
	}
	s := &mp3Streams
	s.mu.Lock()
	s.next++
	key := s.next
	s.mu.Unlock()
	gstPadAddProbe(pad, gstPadProbePushedBuffer, s.buffer, key, s.probeFreed)
	gstObjectUnref(pad)
}

// mp3StreamBuffer changes the first bytes a parser gets, on the streaming thread, and removes itself: the parser reads the header once and keeps what it says across seeks. It holds back buffers that end inside the header until the rest came, as a slow server sends them. A live stream that starts with a file's header plays on past that file's end, as the parser trims only up to it.
func mp3StreamBuffer(_, info, key uintptr) int32 {
	probe := (*gstPadProbeInfo)(cPointer(info))
	buffer := probe.data
	if held := holdMP3Stream(key, 0); held != 0 {
		// Both references go into the result, which keeps the first one's flags and times.
		buffer = gstBufferAppend(held, buffer)
	}
	var start [mp3tag.HeaderSize]byte
	if gstBufferExtract(buffer, 0, unsafe.Pointer(&start[0]), uintptr(len(start))) < uintptr(len(start)) {
		holdMP3Stream(key, buffer)
		probe.data = 0
		return gstPadProbeHandled
	}
	if patch := mp3tag.Find(bytes.NewReader(start[:])); patch != (mp3tag.Patch{}) {
		patch.Apply(start[:], 0)
		buffer = gstMiniObjectMakeWritable(buffer)
		gstBufferFill(buffer, 0, unsafe.Pointer(&start[0]), uintptr(len(start)))
	}
	probe.data = buffer
	return gstPadProbeRemove
}

// holdMP3Stream keeps buffer for the probe key and gives the one it held before.
func holdMP3Stream(key, buffer uintptr) uintptr {
	s := &mp3Streams
	s.mu.Lock()
	defer s.mu.Unlock()
	held := s.held[key]
	s.held[key] = buffer
	return held
}

// mp3StreamProbeFreed runs as the probe goes, by itself or with its pad.
func mp3StreamProbeFreed(key uintptr) {
	if held := holdMP3Stream(key, 0); held != 0 {
		gstMiniObjectUnref(held)
	}
	mp3Streams.mu.Lock()
	delete(mp3Streams.held, key)
	mp3Streams.mu.Unlock()
}
