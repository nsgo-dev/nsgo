//go:build darwin

package apple

import (
	"encoding/binary"
	"structs"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

type mtAudioBuffer struct {
	_               structs.HostLayout
	channels, bytes uint32
	data            unsafe.Pointer
}

var mtTap struct {
	once      sync.Once
	ok        bool
	create    func(uintptr, *[52]byte, uint32, *uintptr) int32
	getSource func(uintptr, int64, unsafe.Pointer, *uint32, uintptr, *int64) int32
	process   uintptr
}

func loadMonoAudioTap() bool {
	mtTap.once.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/MediaToolbox.framework/MediaToolbox", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&mtTap.create, lib, "MTAudioProcessingTapCreate")
		purego.RegisterLibFunc(&mtTap.getSource, lib, "MTAudioProcessingTapGetSourceAudio")
		mtTap.process = purego.NewCallback(processMonoAudioTap)
		mtTap.ok = true
	})
	return mtTap.ok
}

// processMonoAudioTap runs on AVFoundation's audio render thread and averages all channels equally in place.
func processMonoAudioTap(tap uintptr, numberFrames int64, _ uint32, bufferList unsafe.Pointer, numberFramesOut *int64, flagsOut *uint32) uintptr {
	if mtTap.getSource(tap, numberFrames, bufferList, flagsOut, 0, numberFramesOut) != 0 || bufferList == nil || numberFramesOut == nil {
		return 0
	}
	frames := int(*numberFramesOut)
	if frames <= 0 {
		return 0
	}
	count := int(*(*uint32)(bufferList))
	if count <= 0 {
		return 0
	}
	// AudioBufferList has a 32-bit mNumberBuffers, 4 bytes of padding on 64-bit, then mBuffers[].
	bufs := unsafe.Slice((*mtAudioBuffer)(unsafe.Add(bufferList, 8)), count)
	if count == 1 {
		ch := int(bufs[0].channels)
		if ch >= 2 && bufs[0].data != nil && int(bufs[0].bytes) >= frames*ch*4 {
			samples := unsafe.Slice((*float32)(bufs[0].data), frames*ch)
			scale := 1 / float32(ch)
			for i := 0; i < len(samples); i += ch {
				var sum float32
				for c := range ch {
					sum += samples[i+c]
				}
				m := sum * scale
				for c := range ch {
					samples[i+c] = m
				}
			}
		}
		return 0
	}
	for i := range count {
		if bufs[i].data == nil || int(bufs[i].bytes) < frames*4 {
			return 0
		}
	}
	if count == 2 {
		l := unsafe.Slice((*float32)(bufs[0].data), frames)
		r := unsafe.Slice((*float32)(bufs[1].data), frames)
		for i := range frames {
			m := 0.5 * (l[i] + r[i])
			l[i], r[i] = m, m
		}
		return 0
	}
	scale := 1 / float32(count)
	for f := range frames {
		var sum float32
		for c := range count {
			sum += *(*float32)(unsafe.Add(bufs[c].data, f*4))
		}
		m := sum * scale
		for c := range count {
			*(*float32)(unsafe.Add(bufs[c].data, f*4)) = m
		}
	}
	return 0
}

// applyItemMono attaches a mono-downmix AVMutableAudioMix to item when mono is true, or clears it when false.
func applyItemMono(item objc.ID, mono bool) {
	if item == 0 {
		return
	}
	if !mono {
		ffi.SendID(item, sel("setAudioMix:"), objc.ID(0))
		return
	}
	if !loadMonoAudioTap() {
		return
	}
	asset := ffi.GetID(item, sel("asset"))
	if asset == 0 {
		return
	}
	tracks := ffi.GetIDOfID(asset, sel("tracksWithMediaType:"), avName("AVMediaTypeAudio"))
	if tracks == 0 {
		return
	}
	n := ffi.GetUint(tracks, sel("count"))
	if n == 0 {
		return
	}
	mixClass := Class("AVMutableAudioMix")
	paramsClass := Class("AVMutableAudioMixInputParameters")
	if mixClass == 0 || paramsClass == 0 {
		return
	}
	list := ffi.GetIDOfUint(objc.ID(Class("NSMutableArray")), sel("arrayWithCapacity:"), n)
	for i := range n {
		track := ffi.GetIDOfUint(tracks, sel("objectAtIndex:"), i)
		params := ffi.GetIDOfID(objc.ID(paramsClass), sel("audioMixInputParametersWithTrack:"), track)
		if params == 0 {
			continue
		}
		// MTAudioProcessingTapCallbacks is #pragma pack(push, 4): 4-byte version followed by six 8-byte pointers (52 bytes total, process at offset 44).
		var cb [52]byte
		binary.LittleEndian.PutUint64(cb[44:], uint64(mtTap.process))
		const postEffects = 1 << 1 // kMTAudioProcessingTapCreationFlag_PostEffects
		var tap uintptr
		if mtTap.create(0, &cb, postEffects, &tap) != 0 || tap == 0 {
			continue
		}
		ffi.SendID(params, sel("setAudioTapProcessor:"), objc.ID(tap))
		Release(tap)
		ffi.SendID(list, sel("addObject:"), params)
	}
	if ffi.GetUint(list, sel("count")) == 0 {
		return
	}
	mix := ffi.GetID(objc.ID(mixClass), sel("audioMix"))
	ffi.SendID(mix, sel("setInputParameters:"), list)
	ffi.SendID(item, sel("setAudioMix:"), mix)
}

func (p *audioPlayer) applyMono() {
	mono := p.audio.mono
	applyItemMono(p.item, mono)
	if p.intro != 0 && p.intro != p.item {
		applyItemMono(p.intro, mono)
	}
	if p.player != 0 {
		if items := ffi.GetID(p.player, sel("items")); items != 0 {
			n := ffi.GetUint(items, sel("count"))
			for i := range n {
				it := ffi.GetIDOfUint(items, sel("objectAtIndex:"), i)
				if it != p.item && it != p.intro {
					applyItemMono(it, mono)
				}
			}
		}
	}
}
