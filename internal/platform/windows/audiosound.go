//go:build windows

package windows

import (
	"cmp"
	"encoding/binary"
	"errors"
	"slices"
	"syscall"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	xaudio              = syscall.NewLazyDLL("xaudio2_9.dll")
	xaCreate            = xaudio.NewProc("XAudio2Create")
	xaCreateWithVersion = xaudio.NewProc("XAudio2CreateWithVersionInfo")
)

// Vtable indexes and packed structures are from xaudio2.h. Voices lack
// the three IUnknown methods that start an IXAudio2 interface.
const (
	xaCreateSourceVoice  = 5
	xaCreateMasterVoice  = 7
	xaGetPerformanceData = 11
	xaVoiceDetails       = 0
	xaVoiceVolume        = 12
	xaVoiceSetMatrix     = 16
	xaVoiceGetMatrix     = 17
	xaVoiceDestroy       = 18
	xaVoiceStart         = 19
	xaVoiceStop          = 20
	xaVoiceSubmit        = 21
	xaVoiceFlush         = 22
	xaVoiceState         = 25
	xaVoiceRate          = 26
	xaEndOfStream        = 0x40
	xaNoSamplesPlayed    = 0x100
	xaGameEffects        = 6
)

type winSound struct {
	format soundFormat
	data   unsafe.Pointer // native PCM memory, freed after its source voices
	size   uint32
}

type soundOutput struct {
	engine      *comObject
	master      *comObject
	clockVoice  *comObject     // silent mono looping voice at sampleRate driving XAudio2's sample clock
	zeroBuf     unsafe.Pointer // native zeroed PCM buffer shared by clockVoice and scheduled silence prefixes
	channels    uint32         // the mastering voice's
	sampleRate  uint32         // the mastering voice's
	clock       xaClock
	voices      []soundVoice // oldest playback first
	ended       func(sound, playback uint32)
	initialized bool // this output holds a COM reference to the thread's apartment
	mono        bool
}

type soundVoice struct {
	voice           *comObject
	format          soundFormat
	sound, playback uint32
	pan             float32
	rate            float32
	paused          bool
	// restricted marks a playback of a scope held to core.Access, which counts against driver.MaxSoundVoices among the restricted playbacks whatever the engine's limit.
	restricted bool
	// matrix is XAudio2's default output matrix into a mastering voice of two or more channels, one row of format.channels levels per output channel, which Voice.Pan scales; nil for a mono output, which takes no pan.
	matrix []float32
	// head is the native copy of a FadeIn's first frames that the playback submitted before its sound, freed once the voice has played it or goes.
	head unsafe.Pointer
	// pending is true while a future StartAt is waiting outside xaScheduleLead (or for clockVoice's first quantum).
	pending          bool
	startAt          time.Time
	remainingDelay   time.Duration
	silenceEndSample uint64
	req              driver.AudioRequest
	clip             *winSound
}

// xaBuffer is XAUDIO2_BUFFER. The zeroed tail represents the optional
// playback and loop regions and the packed pContext pointer.
type xaBuffer struct {
	flags, size uint32
	data        unsafe.Pointer
	tail        [20 + unsafe.Sizeof(uintptr(0))]byte
}

// region sets where the buffer of sound plays for request: from its offset, driver.AudioStartFrame's, and for a looping request over and over from LoopStart to LoopEnd, as driver.AudioLoopFrames keeps them inside it, until its voice stops. The tail is PlayBegin, PlayLength, LoopBegin, LoopLength and LoopCount, in frames: the first pass plays from PlayBegin, which AudioStartFrame keeps before the loop's end as XAudio2 requires, to the loop's end and each after it from LoopBegin. Zero lengths play and loop the whole buffer, which XAudio2 takes only from a PlayBegin of 0, so a buffer played from an offset names both lengths. A looping buffer stays queued until the voice stops, so the voice never goes idle on its own. ok is false for a request that starts past the end of a buffer it does not loop.
func (b *xaBuffer) region(sound *winSound, request *driver.AudioRequest) (ok bool) {
	const loopInfinite = 255 // XAUDIO2_LOOP_INFINITE
	total, rate := int(sound.size)/(4*max(1, int(sound.format.channels))), int(sound.format.rate)
	from, to := 0, total
	if request.Loop {
		from, to = driver.AudioLoopFrames(request.LoopStart, request.LoopEnd, total, rate)
	}
	start, ok := driver.AudioStartFrame(request.Position, request.Loop, from, to, total, rate)
	if !ok {
		return false
	}
	if start > 0 {
		binary.LittleEndian.PutUint32(b.tail[0:], uint32(start))
		binary.LittleEndian.PutUint32(b.tail[4:], uint32(total-start))
	}
	if request.Loop {
		binary.LittleEndian.PutUint32(b.tail[8:], uint32(from))
		if start > 0 || to < total {
			binary.LittleEndian.PutUint32(b.tail[12:], uint32(to-from))
		}
		binary.LittleEndian.PutUint32(b.tail[16:], loopInfinite)
	}
	return true
}

func openSoundOutput() (_ *soundOutput, err error) {
	audioOutputOpens.Add(1)
	const apartmentThreaded = 2
	com, _, _ := coInitializeEx.Call(0, apartmentThreaded)
	initialized := !failed(com)
	if !initialized && uint32(com) != rpcEChangedMode {
		return nil, hresultError("cannot initialize COM for XAudio2", com)
	}
	defer func() {
		if err != nil && initialized {
			coUninitialize.Call()
		}
	}()
	var engine *comObject
	var hr uintptr
	if xaCreateWithVersion.Find() == nil {
		const ntddiWin10 = 0x0a000000
		hr, _, _ = xaCreateWithVersion.Call(uintptr(unsafe.Pointer(&engine)), 0, 0, ntddiWin10)
	} else if xaCreate.Find() == nil {
		const processor1 = 1
		hr, _, _ = xaCreate.Call(uintptr(unsafe.Pointer(&engine)), 0, processor1)
	} else {
		return nil, errors.New("XAudio2 is unavailable")
	}
	if failed(hr) || engine == nil {
		return nil, hresultError("cannot initialize XAudio2", hr)
	}
	var master *comObject
	if hr := engine.call(xaCreateMasterVoice, uintptr(unsafe.Pointer(&master)), 0, 0, 0, 0, 0, xaGameEffects); failed(hr) || master == nil {
		engine.release()
		return nil, hresultError("cannot open the default XAudio2 output", hr)
	}
	var details [4]uint32 // XAUDIO2_VOICE_DETAILS: CreationFlags, ActiveFlags, InputChannels, InputSampleRate
	master.call(xaVoiceDetails, uintptr(unsafe.Pointer(&details)))
	sampleRate := details[3]
	if sampleRate == 0 {
		sampleRate = 48000
	}
	zeroBuf := coAlloc(xaZeroBufBytes)
	if zeroBuf == nil {
		master.call(xaVoiceDestroy)
		engine.release()
		return nil, errors.New("cannot allocate XAudio2 silence buffer")
	}
	clear(unsafe.Slice((*byte)(zeroBuf), xaZeroBufBytes))
	clockVoice, clockErr := openXAClockVoice(engine, sampleRate, zeroBuf)
	if clockErr != nil {
		master.call(xaVoiceDestroy)
		engine.release()
		coTaskMemFree.Call(uintptr(zeroBuf))
		return nil, clockErr
	}
	return &soundOutput{
		engine:      engine,
		master:      master,
		clockVoice:  clockVoice,
		zeroBuf:     zeroBuf,
		channels:    details[2],
		sampleRate:  sampleRate,
		initialized: initialized,
	}, nil
}

// openXAClockVoice starts a silent mono looping source voice at sampleRate so
// soundOutput can read XAudio2's monotonically advancing sample counter without
// registering real-time COM callbacks on the audio thread.
func openXAClockVoice(engine *comObject, sampleRate uint32, zeroBuf unsafe.Pointer) (*comObject, error) {
	var wave [18]byte
	const waveFloat = 3
	binary.LittleEndian.PutUint16(wave[0:], waveFloat)
	binary.LittleEndian.PutUint16(wave[2:], 1)
	binary.LittleEndian.PutUint32(wave[4:], sampleRate)
	binary.LittleEndian.PutUint32(wave[8:], sampleRate*4)
	binary.LittleEndian.PutUint16(wave[12:], 4)
	binary.LittleEndian.PutUint16(wave[14:], 32)
	var voice *comObject
	if hr := engine.callF(xaCreateSourceVoice, 1<<3, uintptr(unsafe.Pointer(&voice)), uintptr(unsafe.Pointer(&wave)), 0, f32(1), 0, 0, 0); failed(hr) || voice == nil {
		return nil, hresultError("cannot create the XAudio2 clock voice", hr)
	}
	const loopInfinite = 255
	buf := xaBuffer{size: xaZeroBufBytes, data: zeroBuf}
	binary.LittleEndian.PutUint32(buf.tail[16:], loopInfinite)
	if hr := voice.callF(xaVoiceVolume, 1, f32(0), 0); failed(hr) {
		voice.call(xaVoiceDestroy)
		return nil, hresultError("cannot mute the XAudio2 clock voice", hr)
	}
	if hr := voice.call(xaVoiceSubmit, uintptr(unsafe.Pointer(&buf)), 0); failed(hr) {
		voice.call(xaVoiceDestroy)
		return nil, hresultError("cannot queue the XAudio2 clock buffer", hr)
	}
	if hr := voice.call(xaVoiceStart, 0, 0); failed(hr) {
		voice.call(xaVoiceDestroy)
		return nil, hresultError("cannot start the XAudio2 clock voice", hr)
	}
	return voice, nil
}

func (s *soundOutput) clockSamples() uint64 {
	if s == nil || s.clockVoice == nil {
		return 0
	}
	const pointerBytes = unsafe.Sizeof(uintptr(0))
	var state [pointerBytes + 12]byte
	s.clockVoice.call(xaVoiceState, uintptr(unsafe.Pointer(&state)), 0)
	return binary.LittleEndian.Uint64(state[pointerBytes+4:])
}

func (s *soundOutput) performanceLatency() (samples, rate uint32) {
	if s == nil || s.engine == nil || s.sampleRate == 0 {
		return 0, 0
	}
	var perf [64]byte // XAUDIO2_PERFORMANCE_DATA
	s.engine.call(xaGetPerformanceData, uintptr(unsafe.Pointer(&perf)))
	return binary.LittleEndian.Uint32(perf[28:]), s.sampleRate
}

func (s *soundOutput) hasActiveVoices() bool {
	if s == nil {
		return false
	}
	return slices.ContainsFunc(s.voices, func(v soundVoice) bool { return v.sound != 0 })
}

func (s *soundOutput) newVoice(format soundFormat) soundVoice {
	// WAVEFORMATEX is packed. Media Foundation decoded interleaved float PCM.
	var wave [18]byte
	const waveFloat = 3
	align := uint16(format.channels * 4)
	binary.LittleEndian.PutUint16(wave[0:], waveFloat)
	binary.LittleEndian.PutUint16(wave[2:], uint16(format.channels))
	binary.LittleEndian.PutUint32(wave[4:], format.rate)
	binary.LittleEndian.PutUint32(wave[8:], format.rate*uint32(align))
	binary.LittleEndian.PutUint16(wave[12:], align)
	binary.LittleEndian.PutUint16(wave[14:], 32)
	var voice *comObject
	if hr := s.engine.callF(xaCreateSourceVoice, 1<<3, uintptr(unsafe.Pointer(&voice)), uintptr(unsafe.Pointer(&wave)), 0, f32(driver.MaxSoundRate), 0, 0, 0); failed(hr) || voice == nil {
		return soundVoice{}
	}
	v := soundVoice{voice: voice, format: format}
	if s.channels >= 2 {
		v.matrix = make([]float32, format.channels*s.channels)
		voice.call(xaVoiceGetMatrix, 0, uintptr(format.channels), uintptr(s.channels), uintptr(unsafe.Pointer(&v.matrix[0])))
		if !slices.ContainsFunc(v.matrix, func(level float32) bool { return level != 0 }) {
			v.matrix = nil // XAudio2 reported no default mix to scale; the voice plays centered.
		}
	}
	return v
}

// audioOutputMatrix returns the XAudio2 channel matrix derived from base for inChannels input channels: when mono is true, front left and front right rows are averaged equally to sum stereo to mono and ignore pan; otherwise pan scales the front left and front right rows by driver.AudioPanGains.
func audioOutputMatrix(base []float32, inChannels int, pan float32, mono bool) []float32 {
	m := slices.Clone(base)
	if mono {
		for i := range inChannels {
			avg := 0.5 * (m[i] + m[inChannels+i])
			m[i], m[inChannels+i] = avg, avg
		}
		return m
	}
	left, right := driver.AudioPanGains(pan)
	for i := range inChannels {
		m[i] *= left
		m[inChannels+i] *= right
	}
	return m
}

// pan sets v's output matrix from its default, ignoring pan and summing to mono when s.mono is true, or scaling front left and front right by driver.AudioPanGains otherwise.
func (s *soundOutput) pan(v soundVoice, pan float32) uintptr {
	if v.matrix == nil {
		return 0
	}
	in := int(v.format.channels)
	m := audioOutputMatrix(v.matrix, in, pan, s.mono)
	return v.voice.call(xaVoiceSetMatrix, 0, uintptr(in), uintptr(s.channels), uintptr(unsafe.Pointer(&m[0])), 0)
}

func (v soundVoice) idle() bool {
	if v.voice == nil || v.pending {
		return false
	}
	// XAUDIO2_VOICE_STATE is a pointer, a UINT32 count and a packed UINT64 sample count.
	const pointerBytes = unsafe.Sizeof(uintptr(0))
	var state [pointerBytes + 12]byte
	v.voice.call(xaVoiceState, uintptr(unsafe.Pointer(&state)), xaNoSamplesPlayed)
	return binary.LittleEndian.Uint32(state[pointerBytes:]) == 0
}

func (v soundVoice) samplesPlayed() uint64 {
	if v.voice == nil {
		return 0
	}
	const pointerBytes = unsafe.Sizeof(uintptr(0))
	var state [pointerBytes + 12]byte
	v.voice.call(xaVoiceState, uintptr(unsafe.Pointer(&state)), 0)
	return binary.LittleEndian.Uint64(state[pointerBytes+4:])
}

// voiceToRetire is the index of the voice a playback retires before it starts, -1 for none: the oldest playing restricted playback (or oldest paused restricted one if all are paused) when a restricted one would pass driver.MaxSoundVoices of them, else at limit voices (driver.MaxSoundVoices when 0), idle ones included, the oldest idle voice, else the oldest playing voice, else the oldest paused voice.
func voiceToRetire(voices []soundVoice, restricted bool, limit int) int {
	if restricted {
		oldestPlaying, oldestPaused, n := -1, -1, 0
		for i, v := range voices {
			if v.sound != 0 && v.restricted {
				if v.paused {
					if oldestPaused < 0 {
						oldestPaused = i
					}
				} else if oldestPlaying < 0 {
					oldestPlaying = i
				}
				n++
			}
		}
		if n >= driver.MaxSoundVoices {
			if oldestPlaying >= 0 {
				return oldestPlaying
			}
			return oldestPaused
		}
	}
	if len(voices) < max(1, cmp.Or(limit, driver.MaxSoundVoices)) {
		return -1
	}
	if i := slices.IndexFunc(voices, func(v soundVoice) bool { return v.sound == 0 }); i >= 0 {
		return i
	}
	if i := slices.IndexFunc(voices, func(v soundVoice) bool { return !v.paused }); i >= 0 {
		return i
	}
	return 0
}

// play starts a playback of sound id within the request's playback limit; a limit lowered while voices play retires the oldest eligible voice until the new playback fits.
func (s *soundOutput) play(id uint32, sound *winSound, request *driver.AudioRequest) bool {
	now := time.Now()
	s.reap()
	scheduled := !request.StartAt.IsZero() && request.StartAt.After(now)
	deferArm := false
	if scheduled {
		_, clockReady := s.clock.delaySeconds(now, request.StartAt, s.clockSamples(), s.sampleRate)
		deferArm = !clockReady || request.StartAt.Sub(now) > xaScheduleLead
	}
	var v soundVoice
	if !deferArm {
		for i, idle := range s.voices {
			if !idle.pending && !idle.paused && idle.voice != nil && idle.format == sound.format && idle.idle() {
				v = idle
				s.voices = slices.Delete(s.voices, i, i+1)
				break
			}
		}
	}
	for i := voiceToRetire(s.voices, request.Restricted, request.MaxPlaybacks); i >= 0; i = voiceToRetire(s.voices, request.Restricted, request.MaxPlaybacks) {
		s.retire(s.voices[i])
		s.voices = slices.Delete(s.voices, i, i+1)
	}
	if deferArm {
		s.voices = append(s.voices, soundVoice{
			format:     sound.format,
			sound:      id,
			playback:   request.Playback,
			pan:        request.Pan,
			rate:       request.Rate,
			restricted: request.Restricted,
			pending:    true,
			startAt:    request.StartAt,
			req:        *request,
			clip:       sound,
		})
		return true
	}
	if !s.armVoice(&v, id, sound, request, scheduled, now) {
		return false
	}
	s.voices = append(s.voices, v)
	return true
}

// armVoice prepares and starts v on XAudio2 for sound and request. When
// scheduled is true, it prepends exact sample-counted leading silence anchored
// to XAudio2's engine clock so the first sound sample lands at request.StartAt.
func (s *soundOutput) armVoice(v *soundVoice, id uint32, sound *winSound, request *driver.AudioRequest, scheduled bool, now time.Time) bool {
	if v.voice == nil {
		nv := s.newVoice(sound.format)
		if nv.voice == nil {
			return false
		}
		v.voice, v.format, v.matrix = nv.voice, nv.format, nv.matrix
	}
	voice := v.voice
	// An idle voice has played its last head.
	v.freeHead()
	total := int(sound.size) / (4 * max(1, int(sound.format.channels)))
	from, to := 0, total
	if request.Loop {
		from, to = driver.AudioLoopFrames(request.LoopStart, request.LoopEnd, total, int(sound.format.rate))
	}
	buffers, ok := v.fadeIn(sound, request, from, to)
	if !ok {
		voice.call(xaVoiceDestroy)
		v.voice = nil
		return false
	}
	buffer := xaBuffer{flags: xaEndOfStream, size: sound.size, data: sound.data}
	if len(buffers) == 0 {
		buffer.region(sound, request)
		buffers = append(buffers, buffer)
	} else if request.Loop {
		// After a fade's head and the rest of its first pass, the loop goes on at its region rather than where the playback starts: PlayBegin is LoopBegin.
		buffer.region(sound, request)
		binary.LittleEndian.PutUint32(buffer.tail[0:], uint32(from))
		binary.LittleEndian.PutUint32(buffer.tail[4:], uint32(total-from))
		binary.LittleEndian.PutUint32(buffer.tail[12:], uint32(to-from))
		buffers = append(buffers, buffer)
	}
	ready := !failed(voice.callF(xaVoiceVolume, 1, f32(request.Volume), 0)) && !failed(voice.callF(xaVoiceRate, 1, f32(request.Rate), 0)) && !failed(s.pan(*v, request.Pan))
	if !ready {
		voice.call(xaVoiceDestroy)
		v.voice = nil
		v.freeHead()
		return false
	}

	frameBytes := uint32(4 * max(1, int(sound.format.channels)))
	chunkFrames := uint32(xaZeroBufBytes) / frameBytes
	// Require at least two quanta (~20 ms) of leading silence before retrying on
	// a quantum boundary so Stop+Flush can only discard pure silence.
	minRetryFrames := xaScheduleFrames(0.020, sound.format.rate, request.Rate)
	var silenceFrames int64
	var baseSamples uint64

	const maxAttempts = 3
	for attempt := range maxAttempts {
		baseSamples = v.samplesPlayed()
		samplesBefore := s.clockSamples()
		silenceFrames = 0
		if scheduled {
			delaySec, _ := s.clock.delaySeconds(now, request.StartAt, samplesBefore, s.sampleRate)
			silenceFrames = xaScheduleFrames(delaySec, sound.format.rate, request.Rate)
		}
		submitted := true
		for _, span := range xaSilenceSpans(silenceFrames, chunkFrames) {
			sbuf := xaBuffer{size: span.frames * frameBytes, data: s.zeroBuf}
			if span.loopCount > 0 {
				binary.LittleEndian.PutUint32(sbuf.tail[16:], span.loopCount)
			}
			if failed(voice.call(xaVoiceSubmit, uintptr(unsafe.Pointer(&sbuf)), 0)) {
				submitted = false
				break
			}
		}
		for i := range buffers {
			if !submitted || failed(voice.call(xaVoiceSubmit, uintptr(unsafe.Pointer(&buffers[i])), 0)) {
				submitted = false
				break
			}
		}
		if !submitted || failed(voice.call(xaVoiceStart, 0, 0)) {
			voice.call(xaVoiceDestroy)
			v.voice = nil
			v.freeHead()
			return false
		}
		if !scheduled || silenceFrames < minRetryFrames || attempt == maxAttempts-1 {
			break
		}
		if s.clockSamples() == samplesBefore {
			break
		}
		if failed(voice.call(xaVoiceStop, 0, 0)) || failed(voice.call(xaVoiceFlush)) {
			voice.call(xaVoiceDestroy)
			v.voice = nil
			v.freeHead()
			return false
		}
		now = time.Now()
	}

	v.sound, v.playback, v.pan, v.rate, v.paused, v.restricted = id, request.Playback, request.Pan, request.Rate, false, request.Restricted
	v.pending, v.remainingDelay, v.startAt, v.req = false, 0, request.StartAt, *request
	if silenceFrames > 0 {
		v.clip = sound
		v.silenceEndSample = baseSamples + uint64(silenceFrames)
	} else {
		v.clip = nil
		v.silenceEndSample = 0
	}
	return true
}

// armPending moves any unpaused pending scheduled voices that are within
// xaScheduleLead (or past due) onto XAudio2 once the engine clock is running.
// Returns false if XAudio2 failed and the output should be closed.
func (s *soundOutput) armPending(now time.Time) bool {
	if s == nil {
		return false
	}
	s.clock.update(now, s.clockSamples(), s.sampleRate)
	clockReady := !s.clock.pending()
	for i := 0; i < len(s.voices); i++ {
		v := &s.voices[i]
		if !v.pending || v.paused {
			continue
		}
		remaining := v.startAt.Sub(now)
		if remaining > 0 && (!clockReady || remaining > xaScheduleLead) {
			continue
		}
		var pooled soundVoice
		for j := range s.voices {
			if j == i {
				continue
			}
			idle := s.voices[j]
			if idle.sound == 0 && !idle.pending && idle.voice != nil && idle.format == v.clip.format {
				pooled = idle
				s.voices = slices.Delete(s.voices, j, j+1)
				if j < i {
					i--
				}
				v = &s.voices[i]
				break
			}
		}
		v.voice, v.matrix = pooled.voice, pooled.matrix
		req, clip, id := v.req, v.clip, v.sound
		if !s.armVoice(v, id, clip, &req, remaining > 0, now) {
			s.finish(v)
			s.voices = slices.Delete(s.voices, i, i+1)
			return false
		}
	}
	return true
}

// fadeIn is what a playback with a FadeIn submits ahead of the sound, which loops its region from loopFrom to loopTo after them: a native copy of the frames it plays first faded in (driver.SoundFadeHead), which v keeps as its head, and the rest of the sound, or of a loop's first pass or of the region the head ended in (driver.SoundFadeTail), which ends the stream for a playback that does not loop. It is empty without a FadeIn, and false when there is no memory for the head.
func (v *soundVoice) fadeIn(sound *winSound, request *driver.AudioRequest, loopFrom, loopTo int) ([]xaBuffer, bool) {
	channels := int(sound.format.channels)
	n := driver.SoundFadeFrames(request.FadeIn, float64(sound.format.rate), request.Rate)
	if n <= 0 || channels == 0 || sound.size == 0 {
		return nil, true
	}
	total := int(sound.size) / (4 * channels)
	start, ok := driver.AudioStartFrame(request.Position, request.Loop, loopFrom, loopTo, total, int(sound.format.rate))
	if !ok {
		return nil, true
	}
	head, rest := driver.SoundFadeHead(unsafe.Slice((*float32)(sound.data), sound.size/4), channels, start, n, request.Loop, loopFrom, loopTo)
	v.head = coAlloc(uintptr(len(head) * 4))
	if v.head == nil {
		return nil, false
	}
	copy(unsafe.Slice((*float32)(v.head), len(head)), head)
	buffers := []xaBuffer{{size: uint32(len(head) * 4), data: v.head}}
	from, to := driver.SoundFadeTail(rest, total, request.Loop, loopFrom, loopTo)
	if from == to {
		if !request.Loop {
			buffers[0].flags = xaEndOfStream
		}
		return buffers, true
	}
	// PlayBegin and PlayLength, in frames, play the sound from where the head leaves it.
	tail := xaBuffer{size: sound.size, data: sound.data}
	if !request.Loop {
		tail.flags = xaEndOfStream
	}
	binary.LittleEndian.PutUint32(tail.tail[0:], uint32(from))
	binary.LittleEndian.PutUint32(tail.tail[4:], uint32(to-from))
	return append(buffers, tail), true
}

func (v *soundVoice) freeHead() {
	if v.head != nil {
		coTaskMemFree.Call(uintptr(v.head))
		v.head = nil
	}
}

// finish removes a voice's identity before reporting its completion, so a
// reused native source cannot complete its previous playback twice.
func (s *soundOutput) finish(v *soundVoice) {
	sound, playback := v.sound, v.playback
	v.sound, v.playback, v.paused = 0, 0, false
	v.pending, v.remainingDelay, v.silenceEndSample, v.clip = false, 0, 0, nil
	if playback != 0 && s.ended != nil {
		s.ended(sound, playback)
	}
}

func (s *soundOutput) retire(v soundVoice) {
	if v.voice != nil {
		v.voice.call(xaVoiceDestroy)
		v.voice = nil
	}
	v.freeHead()
	s.finish(&v)
}

// reap observes the native queue, whose end includes any live rate changes.
func (s *soundOutput) reap() {
	for i := range s.voices {
		v := &s.voices[i]
		if v.sound != 0 && !v.pending && !v.paused && v.idle() {
			s.finish(v)
		}
	}
}

func (a *windowAudio) setMono(on bool) {
	if a.mono == on {
		return
	}
	a.mono = on
	for _, p := range a.players {
		p.setMono(on)
	}
	if a.output == nil {
		return
	}
	a.output.mono = on
	for _, v := range a.output.voices {
		if v.sound != 0 && !v.pending && v.voice != nil && failed(a.output.pan(v, v.pan)) {
			a.closeOutput()
			return
		}
	}
}

func (a *windowAudio) play(id uint32, r *driver.AudioRequest) {
	sound := a.sounds[id]
	if sound == nil || !(&xaBuffer{}).region(sound, r) {
		a.playbackEnded(id, r.Playback)
		return
	}
	if a.output == nil {
		a.output, _ = openSoundOutput()
		if a.output != nil {
			a.output.ended = a.playbackEnded
			a.output.mono = a.mono
		}
	}
	if a.output == nil || !a.output.play(id, sound, r) {
		// Device failures are silent. The next Play can reopen the default output.
		a.closeOutput()
		a.playbackEnded(id, r.Playback)
		return
	}
	a.watchVoices()
}

func (a *windowAudio) playbackEnded(sound, playback uint32) {
	if playback != 0 && a.w != nil && a.w.audio == a {
		a.report(sound, driver.AudioEvent{Phase: driver.AudioPlaybackEnded, Playback: playback})
	}
}

func (a *windowAudio) controlPlayback(id uint32, r *driver.AudioRequest) {
	if a.output == nil || r.Playback == 0 {
		return
	}
	output := a.output
	output.reap()
	for i := range output.voices {
		v := &output.voices[i]
		if v.sound != id || v.playback != r.Playback {
			continue
		}
		switch r.Command {
		case driver.AudioPlaybackStop:
			output.retire(*v)
			output.voices = slices.Delete(output.voices, i, i+1)
		case driver.AudioPlaybackPause:
			if v.paused {
				return
			}
			if v.pending {
				v.remainingDelay = max(0, v.startAt.Sub(time.Now()))
				v.paused = true
				return
			}
			if failed(v.voice.call(xaVoiceStop, 0, 0)) {
				a.closeOutput()
				return
			}
			v.paused = true
		case driver.AudioPlaybackResume:
			if !v.paused {
				return
			}
			if v.pending {
				now := time.Now()
				v.paused = false
				v.startAt = now.Add(v.remainingDelay)
				v.remainingDelay = 0
				v.req.StartAt = v.startAt
				if !output.armPending(now) {
					a.closeOutput()
					return
				}
				a.watchVoices()
				return
			}
			if failed(v.voice.call(xaVoiceStart, 0, 0)) {
				a.closeOutput()
				return
			}
			v.paused = false
			a.watchVoices()
		default:
			v.pan = r.Pan
			v.req.Volume, v.req.Rate, v.req.Pan = r.Volume, r.Rate, r.Pan
			if v.pending {
				v.rate = r.Rate
				return
			}
			// Re-arm when rate changes before a scheduled onset so the leading
			// silence duration matches the new playback rate.
			if !v.paused && r.Rate != v.rate && v.silenceEndSample > 0 && v.clip != nil && v.samplesPlayed() < v.silenceEndSample {
				if failed(v.voice.call(xaVoiceStop, 0, 0)) || failed(v.voice.call(xaVoiceFlush)) {
					a.closeOutput()
					return
				}
				now := time.Now()
				req := v.req
				if !output.armVoice(v, v.sound, v.clip, &req, v.startAt.After(now), now) {
					output.finish(v)
					output.voices = slices.Delete(output.voices, i, i+1)
					a.closeOutput()
				}
				return
			}
			v.rate = r.Rate
			if failed(v.voice.callF(xaVoiceVolume, 1, f32(r.Volume), 0)) || failed(v.voice.callF(xaVoiceRate, 1, f32(r.Rate), 0)) || failed(output.pan(*v, r.Pan)) {
				a.closeOutput()
			}
		}
		return
	}
}

// watchVoices runs independently of display frames: audio can finish or reach
// its scheduled arming window while the window is hidden. Its native state is
// always read on the window thread.
func (a *windowAudio) watchVoices() {
	output := a.output
	if a.w == nil || a.voiceTimer != nil || output == nil || !slices.ContainsFunc(output.voices, func(v soundVoice) bool {
		return !v.paused && (v.playback != 0 || v.pending)
	}) {
		return
	}
	generation := a.voiceGeneration
	a.voiceTimer = time.AfterFunc(10*time.Millisecond, func() {
		a.w.post(func() {
			if a.voiceGeneration != generation || a.w.audio != a || a.output != output {
				return
			}
			a.voiceTimer = nil
			output.reap()
			if !output.armPending(time.Now()) {
				a.closeOutput()
				return
			}
			a.watchVoices()
		})
	})
}

func (a *windowAudio) stop(id uint32) {
	if a.output != nil {
		a.output.voices = slices.DeleteFunc(a.output.voices, func(v soundVoice) bool {
			if v.sound != id {
				return false
			}
			a.output.retire(v)
			return true
		})
	}
}

func (a *windowAudio) unload(id uint32) {
	if cancel := a.loading[id]; cancel != nil {
		delete(a.loading, id)
		cancel()
	}
	a.stop(id)
	if sound := a.sounds[id]; sound != nil {
		delete(a.sounds, id)
		coTaskMemFree.Call(uintptr(sound.data))
	}
}

func (a *windowAudio) closeOutput() {
	a.voiceGeneration++
	if a.voiceTimer != nil {
		a.voiceTimer.Stop()
		a.voiceTimer = nil
	}
	if a.output != nil {
		for _, v := range a.output.voices {
			a.output.retire(v)
		}
		if a.output.clockVoice != nil {
			a.output.clockVoice.call(xaVoiceDestroy)
			a.output.clockVoice = nil
		}
		if a.output.master != nil {
			a.output.master.call(xaVoiceDestroy)
			a.output.master = nil
		}
		if a.output.engine != nil {
			a.output.engine.release()
			a.output.engine = nil
		}
		if a.output.zeroBuf != nil {
			coTaskMemFree.Call(uintptr(a.output.zeroBuf))
			a.output.zeroBuf = nil
		}
		if a.output.initialized {
			coUninitialize.Call()
		}
		a.output = nil
	}
}
