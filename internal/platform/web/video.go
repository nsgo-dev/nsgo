//go:build js && wasm

package web

import (
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/videoplay"
)

// video is a video view's <video>, as NSH's web backend has it: the
// browser's media element filling the view, reporting its own events.
type video struct {
	el       js.Value
	src      string // the URL it plays, "" for none
	interval time.Duration
	// progress reports EventProgress every interval while playing.
	progress js.Func
	timer    js.Value
	// frameCB backs requestVideoFrameCallback for the current source's first frame.
	frameCB      js.Func
	frameID      js.Value
	framePending bool
	onFirstFrame func()
	onSeek       func(time.Duration)
	// buffering is what EventBuffer last said.
	buffering bool
	buffered  videoplay.BufferedState
	warned    bool // that the browser would not play before a gesture

	loaded, failed, firstFrameReady, firstFrame bool
	paused, made                                bool
	playback                                    videoplay.State
	pip                                         videoPictureInPicture
}

// videoFit is the CSS object-fit of each resize mode.
var videoFit = map[driver.ResizeMode]string{driver.Cover: "cover", driver.Contain: "contain", driver.Stretch: "fill", driver.Center: "none",
	driver.ScaleDown: "scale-down"}

func (s *surface) createVideo(v *view) {
	vd := &video{el: s.element("video")}
	v.video = vd
	vd.pip.el = vd.el
	vd.pip.report = func(state driver.PictureInPictureState) {
		s.send(v, driver.Event{Kind: driver.EventNative, Text: driver.PictureInPictureEventName,
			Data: &driver.PictureInPictureEvent{State: state}})
	}
	vd.el.Set("playsInline", true)
	setStyle(vd.el, map[string]string{"width": "100%", "height": "100%", "border-radius": "inherit", "background": "transparent"})
	v.inner = vd.el
	v.el.Call("appendChild", vd.el)
	vd.progress = js.FuncOf(func(js.Value, []js.Value) any {
		s.videoProgress(v)
		return nil
	})
	vd.onFirstFrame = func() { s.videoFirstFrameReady(v) }
	vd.onSeek = func(t time.Duration) { s.videoBufferedAt(v, t) }
	vd.frameCB = js.FuncOf(func(js.Value, []js.Value) any {
		if !vd.framePending {
			return nil
		}
		vd.framePending = false
		vd.frameID = js.Undefined()
		s.videoFirstFrameReady(v)
		return nil
	})
	on := func(name string, fn func()) { v.listeners.on(vd.el, name, func(js.Value) { fn() }) }
	on("loadstart", func() {
		if vd.el.Call("hasAttribute", "src").Bool() {
			s.send(v, driver.Event{Kind: driver.EventLoadStart})
		}
	})
	on("loadedmetadata", func() {
		if !vd.el.Call("hasAttribute", "src").Bool() || vd.failed {
			return
		}
		vd.loaded = true
		vd.pip.emit("")
		s.send(v, driver.Event{Kind: driver.EventLoad, Duration: vd.seconds("duration"), RateChangeable: true, Size: driver.Size{
			Width:  driver.Points(vd.el.Get("videoWidth").Float()),
			Height: driver.Points(vd.el.Get("videoHeight").Float()),
		}})
		s.videoBuffered(v)
		if !vd.el.Get("paused").Bool() {
			vd.armVideoFrame()
		}
		if vd.readyState() >= 2 && (!vd.framePending || vd.el.Get("paused").Bool()) {
			s.videoFirstFrameReady(v)
		} else {
			s.emitVideoFirstFrame(v)
		}
	})
	on("loadeddata", func() {
		if !vd.loaded || vd.failed || !vd.el.Call("hasAttribute", "src").Bool() {
			return
		}
		s.videoBuffered(v)
		if vd.framePending && !vd.el.Get("paused").Bool() {
			return
		}
		s.videoFirstFrameReady(v)
	})
	on("progress", func() { s.videoBuffered(v) })
	on("seeked", func() { s.videoBuffered(v) })
	on("emptied", func() { vd.pip.emit("") })
	on("enterpictureinpicture", vd.pip.entered)
	on("leavepictureinpicture", func() { vd.pip.emit("") })
	on("play", func() { s.videoPlayback(v) })
	on("playing", func() {
		vd.playback.Completed = false
		s.videoBuffer(v, false)
		vd.stopProgress()
		if v.events.Has(driver.EventProgress) {
			vd.timer = js.Global().Call("setInterval", vd.progress, vd.interval.Milliseconds())
		}
	})
	on("pause", func() {
		s.videoPlayback(v)
		vd.stopProgress()
		s.videoProgress(v)
		if vd.loaded && vd.el.Get("paused").Bool() && vd.readyState() >= 2 {
			s.videoFirstFrameReady(v)
		}
	})
	on("waiting", func() { s.videoBuffer(v, true) })
	on("canplay", func() {
		s.videoBuffer(v, false)
		s.videoBuffered(v)
	})
	on("ended", func() {
		vd.playback.Ended(false, vd.seconds("currentTime"))
		vd.stopProgress()
		s.videoProgress(v)
		s.send(v, driver.Event{Kind: driver.EventEnd})
	})
	on("error", func() {
		vd.failed = true
		vd.cancelVideoFrame()
		vd.stopProgress()
		e := vd.el.Get("error")
		if e.Truthy() && vd.el.Call("hasAttribute", "src").Bool() {
			msg := e.Get("message").String()
			if msg == "" {
				msg = "media error " + e.Get("code").String()
			}
			s.send(v, driver.Event{Kind: driver.EventError, Text: msg})
		}
	})
}

// videoPlayback follows the element’s current state, because queued DOM events may describe an earlier app command. The end’s pause is EventEnd.
func (s *surface) videoPlayback(v *view) {
	vd := v.video
	if vd.el.Get("ended").Bool() {
		vd.playback.Ended(false, vd.seconds("currentTime"))
		return
	}
	if ev, ok := vd.playback.Changed(!vd.el.Get("paused").Bool(), vd.paused, driver.VideoPauseControls); ok {
		s.send(v, ev)
	}
}

// seconds reads one of the element's times in seconds; NaN and the
// infinity of a live stream are 0.
func (vd *video) seconds(name string) time.Duration {
	f := vd.el.Get(name).Float()
	if f != f || f > 1e12 {
		return 0
	}
	return time.Duration(f * float64(time.Second))
}

func (s *surface) videoProgress(v *view) {
	vd := v.video
	at := vd.seconds("currentTime")
	s.videoBufferedAt(v, at)
	s.send(v, driver.Event{Kind: driver.EventProgress, Time: at, Duration: vd.seconds("duration")})
}

func (s *surface) videoBuffered(v *view) {
	s.videoBufferedAt(v, v.video.seconds("currentTime"))
}

func (s *surface) videoBufferedAt(v *view, pos time.Duration) {
	vd := v.video
	if vd == nil || vd.failed || !v.events.Has(driver.EventBuffered) || !vd.el.Truthy() || !vd.el.Call("hasAttribute", "src").Bool() {
		return
	}
	tr := vd.el.Get("buffered")
	var ranges []videoplay.TimeRange
	if tr.Truthy() {
		n := tr.Get("length").Int()
		if n > 0 {
			ranges = make([]videoplay.TimeRange, 0, n)
			for i := range n {
				if r, ok := videoplay.SecondsRange(tr.Call("start", i).Float(), tr.Call("end", i).Float()); ok {
					ranges = append(ranges, r)
				}
			}
		}
	}
	if ev, ok := vd.buffered.UpdateRanges(ranges, pos, vd.seconds("duration")); ok {
		s.send(v, ev)
	}
}

// videoBuffer reports whether the video waits for data when that changed.
func (s *surface) videoBuffer(v *view, on bool) {
	if v.video.buffering == on {
		return
	}
	v.video.buffering = on
	s.send(v, driver.Event{Kind: driver.EventBuffer, Buffering: on})
}

func (vd *video) stopProgress() {
	if vd.timer.Truthy() {
		js.Global().Call("clearInterval", vd.timer)
		vd.timer = js.Undefined()
	}
}

func (vd *video) readyState() int {
	if !vd.el.Truthy() {
		return 0
	}
	rs := vd.el.Get("readyState")
	if rs.Type() != js.TypeNumber {
		return 0
	}
	return rs.Int()
}

func (vd *video) armVideoFrame() {
	vd.cancelVideoFrame()
	if !vd.el.Truthy() || vd.el.Get("requestVideoFrameCallback").Type() != js.TypeFunction {
		return
	}
	vd.framePending = true
	vd.frameID = vd.el.Call("requestVideoFrameCallback", vd.frameCB)
}

func (vd *video) cancelVideoFrame() {
	if vd.framePending && vd.el.Truthy() && vd.el.Get("cancelVideoFrameCallback").Type() == js.TypeFunction {
		vd.el.Call("cancelVideoFrameCallback", vd.frameID)
	}
	vd.framePending = false
	vd.frameID = js.Undefined()
}

func (s *surface) videoFirstFrameReady(v *view) {
	vd := v.video
	if vd == nil || !vd.loaded || vd.failed || vd.firstFrame || !vd.el.Truthy() || !vd.el.Call("hasAttribute", "src").Bool() {
		return
	}
	if vd.el.Get("videoWidth").Float() <= 0 || vd.el.Get("videoHeight").Float() <= 0 {
		return
	}
	vd.firstFrameReady = true
	vd.cancelVideoFrame()
	s.emitVideoFirstFrame(v)
}

func (s *surface) emitVideoFirstFrame(v *view) {
	vd := v.video
	if vd == nil || !vd.loaded || vd.failed || !vd.firstFrameReady || vd.firstFrame {
		return
	}
	if !vd.el.Truthy() || vd.el.Get("videoWidth").Float() <= 0 || vd.el.Get("videoHeight").Float() <= 0 {
		return
	}
	vd.firstFrame = true
	s.send(v, driver.Event{Kind: driver.EventFirstFrame})
}

func (s *surface) setVideo(v *view, c *driver.VideoConfig) {
	vd := v.video
	url := ""
	if c.Source != "" {
		url, _ = imageURL(driver.ImageSource{URI: c.Source})
	}
	sourceChanged := url != vd.src
	playChanged := !vd.made || sourceChanged || c.Paused != vd.paused
	// Native controls may change the element before its queued event runs.
	if !playChanged {
		s.videoPlayback(v)
	}
	vd.paused, vd.made = c.Paused, true
	if sourceChanged {
		vd.playback = videoplay.State{}
		vd.loaded, vd.failed, vd.firstFrameReady, vd.firstFrame = false, false, false, false
		vd.cancelVideoFrame()
		if ev, ok := vd.buffered.Reset(); ok {
			s.send(v, ev)
		}
		vd.src = url
		if url != "" {
			vd.el.Set("src", url)
		} else {
			vd.el.Call("removeAttribute", "src")
			vd.el.Call("load")
		}
	}
	vd.pip.configure(c.PictureInPicture, sourceChanged)
	vd.interval = c.ProgressInterval
	el := vd.el
	el.Set("muted", c.Muted)
	el.Set("volume", min(max(c.Volume, 0), 1))
	el.Set("playbackRate", c.Rate)
	el.Set("loop", c.Repeat)
	el.Set("controls", c.Controls)
	fit, ok := videoFit[c.ResizeMode]
	if !ok {
		fit = "contain"
	}
	setStyle(el, map[string]string{"object-fit": fit})
	if !vd.playback.Configure(playChanged) {
		return
	}
	if c.Paused || url == "" {
		vd.playback.Applied(false)
		el.Call("pause")
		if !sourceChanged && url != "" && vd.loaded && vd.readyState() >= 2 {
			s.videoFirstFrameReady(v)
		}
	} else if el.Get("paused").Bool() {
		if vd.playback.Completed {
			if d := vd.seconds("duration"); d > 0 && vd.seconds("currentTime") >= d {
				el.Set("currentTime", 0)
			}
		}
		vd.playback.Applied(true)
		vd.play()
	}
}

// play starts the element, reporting a browser's refusal once.
func (vd *video) play() {
	// Settled either way, with the error when it fails.
	var settled js.Func
	settled = js.FuncOf(func(_ js.Value, args []js.Value) any {
		settled.Release()
		// Browsers only start sound on their own after a user gesture.
		err := args[0]
		if err.Truthy() {
			vd.playback.Applied(!vd.el.Get("paused").Bool())
			if vd.loaded && vd.el.Get("paused").Bool() && vd.readyState() >= 2 && vd.onFirstFrame != nil {
				vd.onFirstFrame()
			}
		}
		if err.Truthy() && err.Get("name").String() == "NotAllowedError" && !vd.warned {
			vd.warned = true
			js.Global().Get("console").Call("warn",
				"nsgo: the browser did not let the video play before a user gesture (muted videos can)")
		}
		return nil
	})
	vd.el.Call("play").Call("then", settled, settled)
}

// seek moves the video to t.
func (vd *video) seek(t time.Duration) {
	t = max(t, 0)
	replay := vd.playback.Completed && t < vd.seconds("duration")
	vd.el.Set("currentTime", t.Seconds())
	if replay {
		vd.playback.Completed = false
		if !vd.paused {
			vd.playback.Applied(true)
			vd.play()
		}
	}
	if vd.onSeek != nil {
		vd.onSeek(t)
	}
}

// release stops the video: a removed media element keeps playing until
// it is collected.
func (vd *video) release() {
	vd.failed = true
	vd.onFirstFrame = nil
	vd.onSeek = nil
	vd.pip.released = true
	vd.pip.invalidate()
	vd.stopProgress()
	vd.cancelVideoFrame()
	if !vd.progress.IsUndefined() {
		vd.progress.Release()
		vd.progress = js.Func{}
	}
	if !vd.frameCB.IsUndefined() {
		vd.frameCB.Release()
		vd.frameCB = js.Func{}
	}
	if vd.el.Truthy() {
		vd.el.Call("pause")
		vd.el.Call("removeAttribute", "src")
		vd.el.Call("load")
	}
}
