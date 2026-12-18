package main

import (
	"encoding/binary"
	"math"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// audioRate is the sample rate of the sounds the gallery makes.
const audioRate = 44100

// tone is one note of a made sound: a frequency for a duration from a start, at a level, panned from -1 (left) to 1 (right).
type tone struct {
	start, length time.Duration
	freq, level   float64
	pan           float64
	// bright adds odd harmonics, for a harder edge.
	bright bool
}

// moment is a kind of moment in an app, with the sound the gallery makes for it.
type moment struct {
	name  string
	label func(locales.Messages) string
	tones []tone
}

var moments = []moment{
	{"tap", locales.Messages.AudioTap, []tone{{length: 30 * time.Millisecond, freq: 1800, level: 0.5}}},
	{"success", locales.Messages.AudioSuccess, []tone{
		{length: 90 * time.Millisecond, freq: 1046.5, level: 0.4},
		{start: 80 * time.Millisecond, length: 90 * time.Millisecond, freq: 1318.5, level: 0.4},
		{start: 160 * time.Millisecond, length: 220 * time.Millisecond, freq: 1568, level: 0.4},
	}},
	{"message", locales.Messages.AudioMessage, []tone{
		{length: 180 * time.Millisecond, freq: 1174.7, level: 0.35},
		{start: 120 * time.Millisecond, length: 320 * time.Millisecond, freq: 880, level: 0.35},
	}},
	{"warning", locales.Messages.AudioWarning, []tone{
		{length: 120 * time.Millisecond, freq: 880, level: 0.35, bright: true},
		{start: 180 * time.Millisecond, length: 120 * time.Millisecond, freq: 880, level: 0.35, bright: true},
	}},
	{"error", locales.Messages.AudioError, []tone{
		{length: 140 * time.Millisecond, freq: 392, level: 0.35, bright: true},
		{start: 130 * time.Millisecond, length: 260 * time.Millisecond, freq: 261.6, level: 0.35, bright: true},
	}},
}

// tuneWAV is the player's track: twenty seconds of a slow arpeggio whose notes move from left to right, so a pan and mono output can be heard.
var tuneWAV = sync.OnceValue(func() []byte {
	chords := [][]float64{{261.6, 329.6, 392, 523.3}, {220, 261.6, 329.6, 440}, {174.6, 220, 261.6, 349.2}, {196, 246.9, 293.7, 392}}
	const step = 250 * time.Millisecond
	var tones []tone
	for bar := range 5 {
		for i, chord := range chords {
			for n, f := range chord {
				at := time.Duration(bar*16+i*4+n) * step
				tones = append(tones, tone{start: at, length: 3 * step, freq: f, level: 0.22, pan: float64(n)/1.5 - 1})
			}
		}
	}
	return synthWAV(tones, true)
})

// synthWAV renders tones as 16-bit PCM in a WAV file, in stereo or mono.
func synthWAV(tones []tone, stereo bool) []byte {
	var end time.Duration
	for _, t := range tones {
		end = max(end, t.start+t.length)
	}
	frames := int(end.Seconds() * audioRate)
	channels := 1
	if stereo {
		channels = 2
	}
	mix := make([]float64, frames*channels)
	for _, t := range tones {
		first, count := int(t.start.Seconds()*audioRate), int(t.length.Seconds()*audioRate)
		left, right := 1.0, 1.0
		if stereo {
			// An equal-power pan, as audio.Voice's.
			angle := (t.pan + 1) * math.Pi / 4
			left, right = math.Cos(angle)*math.Sqrt2, math.Sin(angle)*math.Sqrt2
		}
		for i := range count {
			at := float64(i) / audioRate
			// A five-millisecond attack, then an exponential fall to silence at the note's end.
			env := math.Min(1, at/0.005) * math.Exp(-4*float64(i)/float64(count)) * (1 - float64(i)/float64(count))
			s := math.Sin(2 * math.Pi * t.freq * at)
			if t.bright {
				s += math.Sin(6*math.Pi*t.freq*at)/3 + math.Sin(10*math.Pi*t.freq*at)/5
			}
			v := s * env * t.level
			if f := first + i; f < frames {
				if stereo {
					mix[2*f] += v * left
					mix[2*f+1] += v * right
				} else {
					mix[f] += v
				}
			}
		}
	}
	data := make([]byte, 44+2*len(mix))
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(len(data)-8))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1)
	binary.LittleEndian.PutUint16(data[22:], uint16(channels))
	binary.LittleEndian.PutUint32(data[24:], audioRate)
	binary.LittleEndian.PutUint32(data[28:], uint32(audioRate*2*channels))
	binary.LittleEndian.PutUint16(data[32:], uint16(2*channels))
	binary.LittleEndian.PutUint16(data[34:], 16)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], uint32(2*len(mix)))
	for i, v := range mix {
		binary.LittleEndian.PutUint16(data[44+2*i:], uint16(int16(math.Round(math.Max(-1, math.Min(1, v))*32767))))
	}
	return data
}

// noAudio is a note in place of a card on a platform with no audio.
func noAudio(cx *core.Scope) core.Node {
	return Note{Text: locales.For(cx).AudioThisPlatformCannotPlayAudio()}
}

// soundsCard plays a sound for each kind of moment, overlapping, panned as the tabs say.
func soundsCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	pan := core.NewSignal(cx, float32(0))
	mono := core.NewSignal(cx, false)
	// sounds holds what has loaded, by moment, and loaded counts them so the buttons follow.
	sounds := map[string]*audio.Sound{}
	loaded := core.NewSignal(cx, 0)
	failure := core.NewSignal(cx, "")
	if cx.Env().CanPlayAudio() {
		for _, m := range moments {
			audio.LoadSound(cx, audio.Source{Data: synthWAV(m.tones, false)}, func(s *audio.Sound, err error) {
				if err != nil {
					failure.Set(err.Error())
					return
				}
				sounds[m.name] = s
				loaded.Set(len(sounds))
			})
		}
	}
	// Mono output is the engine's, so leaving the page puts it back.
	cx.Cleanup(func() {
		if mono.GetUntracked() {
			audio.SetMonoOutput(cx, false)
		}
	})
	buttons := make([]core.Node, len(moments))
	for i, m := range moments {
		buttons[i] = ui.Button{Text: m.label(tr), Variant: ui.ButtonSecondary, TestID: "sound-" + m.name,
			Disabled: func() bool { return loaded.Get() >= 0 && sounds[m.name] == nil },
			OnPress: func() {
				if s := sounds[m.name]; s != nil {
					s.Play(audio.Voice{Pan: pan.GetUntracked()})
				}
			}}
	}
	children := []core.Node{noAudio(cx)}
	if cx.Env().CanPlayAudio() {
		children = []core.Node{
			core.View{Style: core.Style{Direction: core.Row, Gap: 8, Wrap: core.Wrap}, Children: buttons},
			ui.Tabs[float32]{Equal: true, Options: []ui.Option[float32]{{Value: -1, Label: tr.AudioLeft()}, {Value: 0, Label: tr.AudioCenter()}, {Value: 1, Label: tr.AudioRight()}}, Value: pan.Get, OnChange: pan.Set},
			ui.Switch{Checked: mono.Get, Label: tr.AudioMonoOutput(), OnChange: func(on bool) {
				mono.Set(on)
				audio.SetMonoOutput(cx, on)
			}},
			core.Show{When: func() bool { return failure.Get() != "" }, Then: func(*core.Scope) core.Node { return Note{TextFunc: failure.Get} }},
		}
	}
	return Card{Title: tr.AudioSounds(), Description: tr.AudioShortSoundsDecodedOnce(), TestID: "sounds", Children: children}
}

// playerCard plays a long track with its position, pausing, seeking, looping and a rate.
func playerCard(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	colors := ui.ColorsOf(cx)
	if !cx.Env().CanPlayAudio() {
		return Card{Title: tr.AudioPlayer(), Description: tr.AudioLongAudioWithItsPosition(), Children: []core.Node{noAudio(cx)}}
	}
	state := core.NewSignal(cx, audio.PlayerIdle)
	buffering := core.NewSignal(cx, false)
	pos, dur := core.NewSignal(cx, time.Duration(0)), core.NewSignal(cx, time.Duration(0))
	loop := core.NewSignal(cx, false)
	rate := core.NewSignal(cx, float32(1))
	var p *audio.Player
	p = audio.NewPlayer(cx, audio.Source{Data: tuneWAV()}, audio.PlayerOptions{
		OnLoad:     dur.Set,
		OnProgress: func(at, d time.Duration) { pos.Set(at); dur.Set(d) },
		OnBuffer:   buffering.Set,
		OnPause:    func(audio.PauseReason) { state.Set(p.State()) },
		OnEnd:      func() { state.Set(p.State()) },
		OnError:    func(error) { state.Set(audio.PlayerFailed) },
	})
	play := func() {
		state.Set(audio.PlayerLoading)
		p.Play(func(err error) { state.Set(p.State()) })
	}
	return Card{Title: tr.AudioPlayer(), Description: tr.AudioLongAudioWithItsPosition(), TestID: "audio-player", Actions: []core.Node{core.Dynamic(func(*core.Scope) core.Node {
		switch {
		case state.Get() == audio.PlayerFailed:
			return ui.Badge{Text: tr.MediaError(), Variant: ui.BadgeDanger}
		case state.Get() == audio.PlayerLoading:
			return ui.Badge{Text: tr.AudioLoading()}
		case buffering.Get():
			return ui.Badge{Text: tr.MediaBuffering(), Variant: ui.BadgeWarn}
		case state.Get() == audio.PlayerPlaying:
			return ui.Badge{Text: tr.MediaPlaying(), Variant: ui.BadgeAccent}
		}
		return ui.Badge{Text: tr.MediaPaused()}
	})}, Children: []core.Node{
		core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12}, Children: []core.Node{
			core.Dynamic(func(*core.Scope) core.Node {
				if state.Get() == audio.PlayerPlaying || state.Get() == audio.PlayerLoading {
					return ui.IconButton{Variant: ui.IconButtonPrimary, Icon: lucide.Pause, Label: tr.MediaPause(), OnPress: p.Pause}
				}
				return ui.IconButton{Variant: ui.IconButtonPrimary, Icon: lucide.Play, Label: tr.MediaPlay(), OnPress: play}
			}),
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Gap: 8}, Children: []core.Node{
				ui.Meter{Value: func() float64 {
					if d := dur.Get(); d > 0 {
						return float64(pos.Get()) / float64(d)
					}
					return 0
				}, Variant: ui.MeterAccent},
				core.View{Style: core.Style{Direction: core.Row}, Children: []core.Node{
					core.Text{ContentFunc: func() string { return clockText(pos.Get()) }, Style: core.Style{FlexGrow: 1, FontSize: 13}, StyleFunc: ui.Colored(colors.Muted)},
					ui.Textf(func() string { return clockText(dur.Get()) }, 13, ui.Regular, colors.Faint),
				}},
			}},
			ui.Button{Text: tr.MediaRestart(), Variant: ui.ButtonSecondary, OnPress: func() { p.Seek(0); pos.Set(0) }},
		}},
		ui.Tabs[float32]{Equal: true, Options: []ui.Option[float32]{{Value: 0.5, Label: "0.5×"}, {Value: 1, Label: "1×"}, {Value: 1.5, Label: "1.5×"}, {Value: 2, Label: "2×"}}, Value: rate.Get, OnChange: func(r float32) {
			rate.Set(r)
			p.SetRate(r)
		}},
		ui.Switch{Checked: loop.Get, Label: tr.AudioLoop(), OnChange: func(on bool) {
			loop.Set(on)
			p.SetLoop(on)
		}},
	}}
}

// audioDemo is sounds for an app's moments and a player for long audio.
func audioDemo(cx *core.Scope) core.Node {
	return demoPage(cx, pageProps{}, soundsCard, playerCard)
}
