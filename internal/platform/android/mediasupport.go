//go:build android || nsgoandroidhost

package android

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// mediaSupportHost answers core.CanPlayMedia and core.MediaDecoders from MediaCodecList's decoders (Decoders.java), which MediaPlayer picks from.
type mediaSupportHost struct{}

func init() { driver.MediaSupportHost = mediaSupportHost{} }

// androidContainers are the media types of the files Android's extractors read.
var androidContainers = map[string]bool{
	"video/mp4": true, "audio/mp4": true, "audio/x-m4a": true, "video/quicktime": true,
	"video/3gpp": true, "audio/3gpp": true,
	"video/webm": true, "audio/webm": true, "video/x-matroska": true, "audio/x-matroska": true,
	"video/ogg": true, "audio/ogg": true, "application/ogg": true,
	"audio/mpeg": true, "audio/mp3": true, "audio/aac": true,
	"audio/flac": true, "audio/x-flac": true,
	"audio/wav": true, "audio/x-wav": true, "audio/wave": true,
	"video/mp2t": true, "audio/amr": true,
}

// androidCodecTypes are the MediaCodec types of the streams each codec of a codecs parameter names, by the codec's leading tag.
var androidCodecTypes = map[string]string{
	"avc1":   "video/avc",
	"avc3":   "video/avc",
	"hvc1":   "video/hevc",
	"hev1":   "video/hevc",
	"vp8":    "video/x-vnd.on2.vp8",
	"vp9":    "video/x-vnd.on2.vp9",
	"vp09":   "video/x-vnd.on2.vp9",
	"av01":   "video/av01",
	"opus":   "audio/opus",
	"vorbis": "audio/vorbis",
	"flac":   "audio/flac",
	"mp3":    "audio/mpeg",
	"mp4a":   "audio/mp4a-latm",
}

// CanPlayMedia needs a container the extractors read and a decoder for each codec. Another container is MediaMaybe, as a device maker may add extractors.
func (mediaSupportHost) CanPlayMedia(t driver.MediaType) driver.MediaSupport {
	if !androidContainers[t.Type] || len(t.Codecs) == 0 {
		return driver.MediaMaybe
	}
	list, err := runtimeDecoders()
	if err != nil {
		return driver.MediaMaybe
	}
	for _, codec := range t.Codecs {
		if len(list.of(codec)) == 0 {
			return driver.MediaUnsupported
		}
	}
	return driver.MediaProbably
}

// MediaDecoders names the decoders of each of t's codecs in MediaCodecList's order, the order MediaPlayer tries them.
func (mediaSupportHost) MediaDecoders(t driver.MediaType) []string {
	list, err := runtimeDecoders()
	if err != nil {
		return nil
	}
	var names []string
	for _, codec := range t.Codecs {
		for _, name := range list.of(codec) {
			if !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
	}
	return names
}

// decoderList is a msgDecodersReply: MediaCodecList's decoders, each with the MediaCodec types it decodes, the types ImageDecoder reads, and optional resolved font families.
type decoderList struct {
	err      string
	decoders []mediaDecoder
	images   []string
	fonts    driver.FontRuntime
}

type mediaDecoder struct {
	name  string
	types []string
}

// of names the decoders of codec, of a codecs parameter, none for a codec without a type here.
func (l *decoderList) of(codec string) []string {
	tag, _, _ := strings.Cut(strings.ToLower(codec), ".")
	t, ok := androidCodecTypes[tag]
	if !ok {
		return nil
	}
	var names []string
	for _, d := range l.decoders {
		if slices.Contains(d.types, t) {
			names = append(names, d.name)
		}
	}
	return names
}

var decoderLists processRequests[decoderList]

// decoders is the runtime's list, which does not change while the process runs.
var decoders struct {
	mu   sync.Mutex
	list *decoderList
}

// decodersWait bounds the runtime's answer, as core.CanPlayMedia's and core.NativeRuntime's callers have no context. MediaCodecList reads the device's codec list in milliseconds.
const decodersWait = 5 * time.Second

// runtimeDecoders asks the runtime for its decoders once, and again after a request that failed.
func runtimeDecoders() (*decoderList, error) {
	decoders.mu.Lock()
	defer decoders.mu.Unlock()
	if decoders.list != nil {
		return decoders.list, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), decodersWait)
	defer cancel()
	list, err := decoderLists.ask(ctx, featDecoders, extDecoders, func(*writer) {})
	if err != nil {
		return nil, err
	}
	if list.err != "" {
		return nil, errors.New("android: MediaCodecList: " + list.err)
	}
	decoders.list = &list
	return decoders.list, nil
}

// deliverDecoders hands a msgDecodersReply to the request waiting for it.
func deliverDecoders(payload []byte) {
	rd := reader{buf: payload}
	id := rd.u32()
	l := decoderList{err: rd.str()}
	// Each decoder takes at least its name's and its types' counts, and each type its length.
	for range min(int(rd.u32()), len(rd.buf)/8) {
		d := mediaDecoder{name: rd.str()}
		for range min(int(rd.u32()), len(rd.buf)/4) {
			d.types = append(d.types, strings.ToLower(rd.str()))
		}
		l.decoders = append(l.decoders, d)
	}
	for range min(int(rd.u32()), len(rd.buf)/4) {
		l.images = append(l.images, rd.str())
	}
	// Newer runtimes append resolved UI, sans-serif, serif and monospace family names; older runtimes end after images.
	if len(rd.buf) > 0 {
		l.fonts = driver.FontRuntime{
			UI:        strings.TrimSpace(rd.str()),
			SansSerif: strings.TrimSpace(rd.str()),
			Serif:     strings.TrimSpace(rd.str()),
			Monospace: strings.TrimSpace(rd.str()),
		}
	}
	decoderLists.deliver(id, l)
}
