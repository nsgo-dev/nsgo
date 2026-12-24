package driver

import (
	"math"
	"time"
)

// The default limits a sound is held to, from NSH: its encoded bytes, which the platform's reader checks before decoding; its decoded length, which the platform decodes no more of; the sounds one engine holds and their decoded bytes, which the core counts; and the playbacks at once, past which the platform stops the oldest.
const (
	MaxSoundBytes    = 8 << 20
	MaxSoundDuration = 5 * time.Second
	MaxSounds        = 64
	MaxDecodedBytes  = 16 << 20
	MaxSoundVoices   = 32
	// MaxSoundFadeIn bounds a playback's FadeIn: the longest sound.
	MaxSoundFadeIn = MaxSoundDuration
)

// The limits on the track a looping player decodes into memory to repeat it without a gap where the platform's streaming player cannot (Linux and the web): its encoded bytes and its decoded length. A larger or longer track streams through a decoder of its own on Linux and loops with a seek at its end on the web.
const (
	MaxGaplessLoopBytes    = 32 << 20
	MaxGaplessLoopDuration = 5 * time.Minute
)

// The rates a sound's playback plays at, which core clamps it to: the range the native and web backends' voices all honour, Apple's AVAudioUnitVarispeed being the narrowest at 0.25 to 4. The web's AudioBufferSourceNode playbackRate and Linux's resampled input caps take any positive rate, Android's SoundPool clamps to 0.125 to 8 from Android 11, and Windows creates its XAudio2 source voices with MaxSoundRate as their maximum frequency ratio, where XAudio2's default is 2. Mini games hand the rate to their platform's WebAudio buffer source. Players keep 0.5 to 2.
const (
	MinSoundRate = 0.25
	MaxSoundRate = 4
)

// MaxSoundVolume is the gain a sound's playback plays at most, which core clamps it to: 4, about +12 dB, so a cue can stand out over the others without lowering every other sound to make room. The web's GainNode, Apple's voice mixer (an AVAudioMixerNode's outputVolume), Linux's audiomixer pads (up to 10) and Windows's XAudio2 source voices amplify past 1, and mini games hand the volume to their platform's WebAudio gain. Android's SoundPool plays at most 1, as its AudioTrack refuses a gain above it, so Android sends at most 1. Players keep 0 to 1.
const MaxSoundVolume = 4

// AudioCommand is what an ItemAudio asks of a sound or a player.
type AudioCommand uint8

const (
	// AudioLoad has the platform read sound Count's Source, failing with AudioQuotaExceeded past MaxBytes, and decode at most MaxDuration of it into memory, reporting AudioLoaded or AudioFailure.
	AudioLoad AudioCommand = iota
	// AudioPlay starts a playback of sound Count at Volume, Rate and Pan over those playing, Position into it (AudioStartFrame), repeating from LoopStart at LoopEnd when Loop is set. A nonzero Playback gets AudioPlaybackEnded when it stops.
	AudioPlay
	// AudioStop stops every playback of sound Count.
	AudioStop
	// AudioUnload frees sound Count, its playbacks stopped. Nothing is reported of it after this.
	AudioUnload
	// AudioOpen makes player Count for Source, with Volume, Rate, Loop, Session and ProgressInterval, starting at Position. It loads nothing: another command follows it in the same batch.
	AudioOpen
	// AudioPreload has player Count load without playing, reporting AudioOpened once it knows its duration.
	AudioPreload
	// AudioResume plays player Count from where it is, loading it first if it has not or failed, and reports AudioPlaying. After AudioEnded it plays from the start, unless an AudioSeek came since.
	AudioResume
	// AudioPause pauses player Count, reporting AudioPaused.
	AudioPause
	// AudioSeek moves player Count to Position, clamped to its duration, once it can seek, and reports AudioProgress from there.
	AudioSeek
	// AudioSet changes player Count's Volume, Rate and Loop.
	AudioSet
	// AudioClose stops and frees player Count. Nothing is reported of it after this.
	AudioClose
	// AudioReadLatency reads the current output route's latency.
	AudioReadLatency
	// AudioPlaybackSet updates Playback's volume, rate and pan.
	AudioPlaybackSet
	// AudioPlaybackStop stops Playback alone.
	AudioPlaybackStop
	// AudioPlaybackPause pauses Playback without ending it.
	AudioPlaybackPause
	// AudioPlaybackResume resumes a paused Playback from where it paused.
	AudioPlaybackResume
	// AudioSetMono mixes the engine's audio output down to mono when Mono is true.
	AudioSetMono
	// AudioObserve starts observing system audio interruptions, route changes, other-app audio, and (on the web) the first allowed user gesture.
	AudioObserve
	// AudioSetOutputDevice selects the preferred output device ID for the surface's sounds and players ("" resets to the system default).
	AudioSetOutputDevice
	// AudioSetRoute selects the preferred voice-call output route on platforms that support mobile voice routing.
	AudioSetRoute
)

var audioCommandNames = [...]string{"load", "play", "stop", "unload", "open", "preload", "resume", "pause", "seek", "set", "close", "read-latency", "playback-set", "playback-stop", "playback-pause", "playback-resume", "set-mono", "observe", "set-output-device", "set-route"}

// String returns the command's name, as traces print it: load, play, ...
func (c AudioCommand) String() string {
	if int(c) < len(audioCommandNames) {
		return audioCommandNames[c]
	}
	return "audio-command"
}

// AudioRequest is an ItemAudio's request. Count numbers the sound or the player, from one counter of the process, so a sound's and a player's are never the same.
type AudioRequest struct {
	Command AudioCommand
	// Playback identifies one playback of the sound named by Count. Zero plays without tracking it.
	Playback uint32
	// Source is AudioLoad's and AudioOpen's: an "asset:" path in the app's resources, a file path or file: URL, a data: URL, an http(s) URL, or Data. A platform reads it as it reads an image's.
	Source ImageSource
	// MaxBytes, MaxDecodedBytes and MaxDuration bound AudioLoad.
	MaxBytes, MaxDecodedBytes int64
	MaxDuration               time.Duration
	// MaxPlaybacks bounds AudioPlay; a Restricted playback is also held to MaxSoundVoices among the restricted playbacks on the same output.
	MaxPlaybacks int
	Restricted   bool
	// Pan runs from -1 (full left) to 1 (full right), AudioPlay's and AudioPlaybackSet's. Volume runs from 0 to MaxSoundVolume for AudioPlay and AudioPlaybackSet, and from 0 to 1 for AudioOpen and AudioSet. Rate runs from MinSoundRate to MaxSoundRate for AudioPlay and AudioPlaybackSet, and from 0.5 to 2 for AudioOpen and AudioSet.
	Volume, Rate, Pan float32
	// StartAt is AudioPlay's scheduled start in the engine clock's time.
	StartAt time.Time
	// FadeIn is AudioPlay's: the playback's gain ramps linearly from silence to its volume over this long from its first sample, at most MaxSoundFadeIn. Zero starts it at its volume.
	FadeIn time.Duration
	// Loop repeats a playback of a sound or a player, from LoopStart once it reaches LoopEnd: a player's from AudioOpen (AudioLoopEnd), which sends no AudioEnded while it loops, and a sound playback's from AudioPlay, which keeps them inside its decoded buffer (AudioLoopFrames).
	Loop               bool
	LoopStart, LoopEnd time.Duration
	// Session is a player's: what it does to other apps' audio while it plays. Sounds mix with other apps' audio.
	Session AudioSession
	// ProgressInterval is the time between a playing player's AudioProgress reports, at least 16 milliseconds.
	ProgressInterval time.Duration
	// Position is AudioOpen's and AudioSeek's, and AudioPlay's offset into the sound, which is never negative.
	Position time.Duration
	// Mono is AudioSetMono's: true sums stereo output to mono and ignores voice pan.
	Mono bool
	// Device is AudioSetOutputDevice's: the output device ID, or "" for the system default.
	Device string
	// Route is AudioSetRoute's: the preferred voice-call output route.
	Route AudioOutputRoute
}

// AudioLoopStart keeps a loop's start inside a finite track. An offset at or beyond the end falls back to the start of the track.
func AudioLoopStart(offset, duration time.Duration) time.Duration {
	if offset >= duration {
		return 0
	}
	return max(0, offset)
}

// AudioLoopEnd is where a loop from start, an AudioLoopStart, starts over in a track of duration: end when it lies after start and before the end of the track, else the end of the track. A track whose duration is not known, 0, loops at its end.
func AudioLoopEnd(start, end, duration time.Duration) time.Duration {
	if end <= start || end >= duration {
		return duration
	}
	return end
}

// AudioLoopFrames is a looping sound playback's region in a decoded buffer of total frames at rate frames a second: from, LoopStart's frame, and to, LoopEnd's, kept inside the buffer as AudioLoopStart and AudioLoopEnd keep them, so zero values, or a region that rounds to no frame, give the whole buffer, 0 to total.
func AudioLoopFrames(start, end time.Duration, total, rate int) (from, to int) {
	if f := audioFrame(start, rate); start > 0 && f < int64(total) {
		from = int(f)
	}
	if t := audioFrame(end, rate); end > 0 && t > int64(from) && t < int64(total) {
		return from, int(t)
	}
	return from, total
}

// AudioStartFrame is the frame of a decoded buffer of total frames at rate frames a second that a sound playback starts at, offset into the sound (AudioPlay's Position): offset's frame, or for a looping playback over from to to (AudioLoopFrames, 0 to total for the whole buffer), where the loop is once it has played that far from the start (AudioLoopAt), so the first pass starts before to and each after it from from. ok is false for a playback that does not loop and starts at or past the end of the buffer, which ends at once without playing; an offset of zero or less starts at frame 0.
func AudioStartFrame(offset time.Duration, loop bool, from, to, total, rate int) (frame int, ok bool) {
	if offset <= 0 {
		return 0, true
	}
	f := audioFrame(offset, rate)
	switch {
	case !loop:
		if f >= int64(total) {
			return 0, false
		}
		return int(f), true
	case f < int64(to):
		return int(f), true
	case to <= from:
		return from, true
	}
	return from + int((f-int64(to))%int64(to-from)), true
}

// audioFrame is the frame d into audio of rate frames a second, rounded down, without overflowing for any duration.
func audioFrame(d time.Duration, rate int) int64 {
	return int64(d/time.Second)*int64(rate) + int64(d%time.Second)*int64(rate)/int64(time.Second)
}

// AudioLoopAt is where a loop over start to end is once it has played to pos from its beginning, in seconds or frames: pos itself until it reaches end, the first pass playing from 0, then as far past start as pos went past end, modulo the loop's length. It is exact for whole frames.
func AudioLoopAt(pos, start, end float64) float64 {
	if pos < end {
		return pos
	}
	if end <= start {
		return start
	}
	return start + math.Mod(pos-end, end-start)
}

// AudioPhase is what an EventAudio reports of a sound or a player.
type AudioPhase uint8

const (
	// AudioLoaded says a sound decoded: Duration, Bytes and Cut.
	AudioLoaded AudioPhase = iota
	// AudioOpened says a player knows its Duration, 0 for a live stream.
	AudioOpened
	// AudioPlaying says a player plays.
	AudioPlaying
	// AudioPaused says a player paused, the app's Pause or the system's, such as an interruption or the app leaving the foreground.
	AudioPaused
	// AudioProgress says where a playing player is, every ProgressInterval and after a seek: Position, Duration, Seeks and Laps. The core reports the position once more as a player pauses or ends, so a platform need not.
	AudioProgress
	// AudioBuffer says whether a player waits for data (Buffering).
	AudioBuffer
	// AudioEnded says a player played to its end; never while it loops.
	AudioEnded
	// AudioFailure says a sound did not load or a player failed, with Error and Message. A player plays nothing more until a command loads it again.
	AudioFailure
	// AudioLatency reports the output route's latency.
	AudioLatency
	// AudioPlaybackEnded reports a sound playback's completion, stop, eviction, or failure to start.
	AudioPlaybackEnded
	// AudioInterrupted reports a system audio interruption beginning or ending (Interruption).
	AudioInterrupted
	// AudioRouteChanged reports an audio output route change (RouteChange).
	AudioRouteChanged
	// AudioOtherAudio reports whether another app's audio is playing (OtherAudio).
	AudioOtherAudio
	// AudioAllowed reports that the platform (the web, after the first trusted user gesture) now allows audio playback.
	AudioAllowed
	// AudioOutputDevicesChanged reports that the system's output devices or default output changed (Devices carries the snapshot when the backend pushes it).
	AudioOutputDevicesChanged
)

// AudioInterruptionKind says whether a system audio interruption began or ended.
type AudioInterruptionKind uint8

const (
	// AudioInterruptionBegan: the system interrupted audio (a call, Siri, audio focus loss, or a browser interruption).
	AudioInterruptionBegan AudioInterruptionKind = iota + 1
	// AudioInterruptionEnded: the interruption ended; AudioInterruption.ShouldResume says the system recommends resuming playback.
	AudioInterruptionEnded
)

// String returns "began", "ended", or "none".
func (k AudioInterruptionKind) String() string {
	switch k {
	case AudioInterruptionBegan:
		return "began"
	case AudioInterruptionEnded:
		return "ended"
	}
	return "none"
}

// AudioInterruption describes a system audio interruption reported to audio.OnInterruption.
type AudioInterruption struct {
	Kind AudioInterruptionKind
	// ShouldResume is true on AudioInterruptionEnded when the system advises resuming playback.
	ShouldResume bool
}

// AudioRouteChange reports why the audio output route changed.
type AudioRouteChange uint8

const (
	// AudioRouteDeviceUnavailable: the active output device went away (headphones unplugged, Bluetooth disconnected, or Android becoming noisy).
	AudioRouteDeviceUnavailable AudioRouteChange = iota + 1
	// AudioRouteNewDevice: a new audio output device became available or the default output changed.
	AudioRouteNewDevice
)

// String returns "device-unavailable", "new-device", or "none".
func (c AudioRouteChange) String() string {
	switch c {
	case AudioRouteDeviceUnavailable:
		return "device-unavailable"
	case AudioRouteNewDevice:
		return "new-device"
	}
	return "none"
}

// AudioPauseReason says why an audio player paused.
type AudioPauseReason uint8

const (
	// AudioPauseApp: the app paused the player.
	AudioPauseApp AudioPauseReason = iota + 1
	// AudioPauseSystem: the system paused the player (interruption, audio focus loss, lost route, or leaving the foreground).
	AudioPauseSystem
)

// String returns "app", "system", or "none".
func (r AudioPauseReason) String() string {
	switch r {
	case AudioPauseApp:
		return "app"
	case AudioPauseSystem:
		return "system"
	}
	return "none"
}

// The errors a sound or a player fails with, named as NSH's, which follow the web's MediaError.
const (
	AudioNotAllowed    = "not-allowed"
	AudioNetwork       = "network"
	AudioDecode        = "decode"
	AudioNotSupported  = "not-supported"
	AudioQuotaExceeded = "quota-exceeded"
	AudioUnavailable   = "unavailable"
	AudioFailed        = "failed"
)

// AudioEvent is an EventAudio's report.
type AudioEvent struct {
	Phase              AudioPhase
	Playback           uint32
	Duration, Position time.Duration
	// Latency is the output route's latency in AudioLatency, zero when unknown.
	Latency time.Duration
	// Bytes is a loaded sound's decoded size, which the core counts against MaxDecodedBytes, and Cut says it was longer than the MaxDuration decoded.
	Bytes int64
	Cut   bool
	// Buffering is AudioBuffer's.
	Buffering bool
	// Seeks counts the AudioSeeks the player applied and Laps the times a looping one started over, so the core drops a report from before the last seek and lets the position go back only with one of them.
	Seeks, Laps uint32
	// PauseReason is AudioPaused's: AudioPauseApp or AudioPauseSystem (zero lets core infer from whether the app asked to pause).
	PauseReason AudioPauseReason
	// Interruption is AudioInterrupted's.
	Interruption AudioInterruption
	// RouteChange is AudioRouteChanged's.
	RouteChange AudioRouteChange
	// OtherAudio is AudioOtherAudio's: whether another app's audio is playing.
	OtherAudio bool
	// Devices is AudioOutputDevicesChanged's optional snapshot when pushed by the backend (such as Android or nsgotest).
	Devices []AudioOutputDevice
	// Error is one of the Audio errors and Message the platform's words.
	Error, Message string
}

// AudioType is the media type the first bytes of a sound or a player's Data say they are, for decoders that go by a file's name or type, as NSH names bytes the app gives: audio/wav, audio/aiff, audio/x-caf, audio/flac, audio/ogg, audio/mp4, audio/mpeg or audio/aac, and application/octet-stream for none of these.
func AudioType(data []byte) string {
	at := func(offset int, magic string) bool {
		return len(data) >= offset+len(magic) && string(data[offset:offset+len(magic)]) == magic
	}
	switch {
	case at(0, "RIFF") && at(8, "WAVE"):
		return "audio/wav"
	case at(0, "FORM") && (at(8, "AIFF") || at(8, "AIFC")):
		return "audio/aiff"
	case at(0, "caff"):
		return "audio/x-caf"
	case at(0, "fLaC"):
		return "audio/flac"
	case at(0, "OggS"):
		return "audio/ogg"
	case at(4, "ftyp"):
		return "audio/mp4"
	case at(0, "ID3"):
		return "audio/mpeg"
	case len(data) >= 2 && data[0] == 0xFF:
		// An MPEG audio frame's sync word: layer bits 00 are AAC's ADTS, the others MP3's.
		switch {
		case data[1]&0xF6 == 0xF0:
			return "audio/aac"
		case data[1]&0xE0 == 0xE0:
			return "audio/mpeg"
		}
	}
	return "application/octet-stream"
}

// AudioPanGains splits pan, from -1 (full left) to 1 (full right) with 0 centered, into left and right channel gains from 0 to 1 using a cosine balance curve: (1, 1) at 0, (1, 0) at -1 and (0, 1) at 1, for backends whose stereo voices take per-channel gains.
func AudioPanGains(pan float32) (left, right float32) {
	switch {
	case pan == 0 || pan != pan:
		return 1, 1
	case pan <= -1:
		return 1, 0
	case pan >= 1:
		return 0, 1
	case pan < 0:
		return 1, float32(math.Cos(float64(-pan) * math.Pi / 2))
	default:
		return float32(math.Cos(float64(pan) * math.Pi / 2)), 1
	}
}

// SoundFadeFrames is how many frames of a sound at sampleRate a FadeIn of d spans for a playback at rate, as backends that fade the samples they queue count it: the ramp lasts d of output time at the rate the playback starts at.
func SoundFadeFrames(d time.Duration, sampleRate float64, rate float32) int {
	if d <= 0 || !(sampleRate > 0) || !(rate > 0) {
		return 0
	}
	return int(math.Round(d.Seconds() * sampleRate * float64(rate)))
}

// FadeSoundIn scales the frames of pcm, interleaved with channels samples each, by a linear ramp of n frames of which pcm's first frame is frame from: frame from+i gets (from+i)/n, so frame 0 is silent, and frames from n on are left as they are.
func FadeSoundIn(pcm []float32, channels, from, n int) {
	if channels <= 0 {
		return
	}
	for i := 0; i*channels < len(pcm) && from+i < n; i++ {
		gain := float32(from+i) / float32(n)
		for c := range channels {
			if j := i*channels + c; j < len(pcm) {
				pcm[j] *= gain
			}
		}
	}
}

// SoundFadeHead is the start of a playback of pcm, interleaved with channels samples a frame, that starts at frame start (AudioStartFrame) and fades in over n frames: a copy of the frames it plays first, faded, and the frame of pcm the playback goes on from after them. A playback that does not loop fades over at most the rest of the sound, rest being its length when nothing is left; one that loops plays on through its region, from loopFrom to loopTo as AudioLoopFrames gives them (the whole sound when they are no region of it), within the head and goes on from where the head ends in it, as AudioLoopAt says.
func SoundFadeHead(pcm []float32, channels, start, n int, loop bool, loopFrom, loopTo int) (head []float32, rest int) {
	if channels <= 0 {
		return nil, 0
	}
	total := len(pcm) / channels
	if n <= 0 || start < 0 || start >= total {
		return nil, 0
	}
	if !loop {
		rest = min(start+n, total)
		head = append([]float32(nil), pcm[start*channels:rest*channels]...)
		FadeSoundIn(head, channels, 0, n)
		return head, rest
	}
	if loopFrom < 0 || loopTo <= loopFrom || loopTo > total {
		loopFrom, loopTo = 0, total
	}
	head, rest = make([]float32, 0, n*channels), start
	for len(head) < n*channels {
		end := min(loopTo, rest+n-len(head)/channels)
		head = append(head, pcm[rest*channels:end*channels]...)
		if rest = end; rest == loopTo {
			rest = loopFrom
		}
	}
	FadeSoundIn(head, channels, 0, n)
	return head, rest
}

// SoundFadeTail is what a playback plays once after its fade head, the frames from to to of its sound, before a looping one repeats its region from loopFrom to loopTo: the rest of a sound that does not loop, of total frames, and of a loop the rest of its first pass, or of the region the head ended in. It is none, from equal to to, when the head ended the sound or at the region's start.
func SoundFadeTail(rest, total int, loop bool, loopFrom, loopTo int) (from, to int) {
	if !loop {
		return min(rest, total), total
	}
	if loopFrom < 0 || loopTo <= loopFrom || loopTo > total {
		loopFrom, loopTo = 0, total
	}
	switch {
	case rest == loopFrom:
		return rest, rest
	case rest < loopFrom:
		return rest, loopFrom
	}
	return rest, loopTo
}
