//go:build js && wasm

package web

import (
	"fmt"
	"strings"
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// webNowPlaying publishes playback metadata, artwork, timeline state and
// transport handlers through the browser's Media Session API
// (navigator.mediaSession), managing created artwork blob URLs and JS callback
// lifetimes so nothing leaks across updates, clears or surface teardown.
type webNowPlaying struct {
	revision         uint32
	update           *driver.NowPlayingUpdate
	artwork          *driver.ImageSource
	artworkURL       string
	artworkSizes     string
	artworkType      string
	artworkObjectURL bool
	handlers         map[string]js.Func
}

func webNowPlayingAvailable(g js.Value) bool {
	if !g.Truthy() {
		return false
	}
	nav := g.Get("navigator")
	if !nav.Truthy() {
		return false
	}
	ms := nav.Get("mediaSession")
	return ms.Truthy() && ms.Get("setActionHandler").Type() == js.TypeFunction
}

func (s *surface) setNowPlaying(revision uint32, update *driver.NowPlayingUpdate) {
	if update == nil {
		s.clearNowPlaying()
		return
	}
	g := js.Global()
	if !webNowPlayingAvailable(g) {
		return
	}
	ms := g.Get("navigator").Get("mediaSession")
	if s.nowPlaying == nil {
		s.nowPlaying = &webNowPlaying{handlers: map[string]js.Func{}}
	}
	n := s.nowPlaying
	n.revision = revision
	n.update = update

	if !sameWebNowPlayingArtwork(n.artwork, update.Info.Artwork) {
		n.setArtwork(s, update.Info.Artwork)
	}

	n.publishMetadata(g, ms, update.Info)
	_ = jsTry(func() {
		ms.Set("playbackState", mediaSessionPlaybackState(update))
	})
	n.publishPositionState(ms, update, time.Now())
	n.syncActionHandlers(s, ms, update)
}

func (s *surface) clearNowPlaying() {
	n := s.nowPlaying
	if n == nil {
		return
	}
	s.nowPlaying = nil
	g := js.Global()
	if webNowPlayingAvailable(g) {
		ms := g.Get("navigator").Get("mediaSession")
		for action, fn := range n.handlers {
			_ = jsTry(func() { ms.Call("setActionHandler", action, js.Null()) })
			fn.Release()
		}
		_ = jsTry(func() { ms.Set("metadata", js.Null()) })
		_ = jsTry(func() { ms.Set("playbackState", "none") })
		if ms.Get("setPositionState").Type() == js.TypeFunction {
			_ = jsTry(func() { ms.Call("setPositionState") })
		}
	} else {
		for _, fn := range n.handlers {
			fn.Release()
		}
	}
	n.handlers = nil
	n.revokeArtwork()
	n.update = nil
	n.artwork = nil
}

func (n *webNowPlaying) revokeArtwork() {
	if n.artworkObjectURL && n.artworkURL != "" {
		urlAPI := js.Global().Get("URL")
		if urlAPI.Truthy() && urlAPI.Get("revokeObjectURL").Type() == js.TypeFunction {
			_ = jsTry(func() { urlAPI.Call("revokeObjectURL", n.artworkURL) })
		}
	}
	n.artworkURL = ""
	n.artworkSizes = ""
	n.artworkType = ""
	n.artworkObjectURL = false
}

func (n *webNowPlaying) setArtwork(s *surface, src *driver.ImageSource) {
	n.revokeArtwork()
	n.artwork = src
	if src == nil || src.Empty() {
		return
	}
	if src.Offscreen != nil {
		if getOff, ok := webOffscreenCanvas.Get(); ok {
			if canvas, _, ok := getOff(s, src.Offscreen, nil); ok && canvas.Truthy() {
				n.artworkURL = canvas.Call("toDataURL", "image/png").String()
				n.artworkType = "image/png"
			}
		}
		return
	}
	if src.Pixels != nil && !src.Pixels.Rect.Empty() {
		n.artworkURL = pixelsURL(src.Pixels)
		n.artworkSizes = fmt.Sprintf("%dx%d", src.Pixels.Rect.Dx(), src.Pixels.Rect.Dy())
		n.artworkType = "image/png"
		return
	}
	if src.Compressed != nil {
		if rgba, err := driver.DecodeCompressedImageToRGBA(src.Compressed); err == nil && rgba != nil && !rgba.Rect.Empty() {
			n.artworkURL = pixelsURL(rgba)
			n.artworkSizes = fmt.Sprintf("%dx%d", rgba.Rect.Dx(), rgba.Rect.Dy())
			n.artworkType = "image/png"
		}
		return
	}
	if len(src.Data) > 0 {
		g := js.Global()
		data := g.Get("Uint8Array").New(len(src.Data))
		js.CopyBytesToJS(data, src.Data)
		mime := sniffArtworkMIME(*src)
		opts := map[string]any{}
		if mime != "" {
			opts["type"] = mime
		}
		blob := g.Get("Blob").New([]any{data}, opts)
		n.artworkURL = g.Get("URL").Call("createObjectURL", blob).String()
		n.artworkType = mime
		n.artworkObjectURL = true
		return
	}
	if path, ok := strings.CutPrefix(src.URI, "asset:"); ok {
		n.artworkURL = resourceURL(path)
		return
	}
	n.artworkURL = src.URI
}

func (n *webNowPlaying) publishMetadata(g, ms js.Value, info driver.NowPlaying) {
	metaCtor := g.Get("MediaMetadata")
	if !metaCtor.Truthy() {
		return
	}
	init := map[string]any{
		"title":  info.Title,
		"artist": info.Artist,
		"album":  info.Album,
	}
	if n.artworkURL != "" {
		entry := map[string]any{"src": n.artworkURL}
		if n.artworkSizes != "" {
			entry["sizes"] = n.artworkSizes
		}
		if n.artworkType != "" {
			entry["type"] = n.artworkType
		}
		init["artwork"] = []any{entry}
	}
	_ = jsTry(func() {
		ms.Set("metadata", metaCtor.New(init))
	})
}

func (n *webNowPlaying) publishPositionState(ms js.Value, update *driver.NowPlayingUpdate, now time.Time) {
	if ms.Get("setPositionState").Type() != js.TypeFunction {
		return
	}
	dur, pos, rate, ok := mediaSessionPositionState(update, now)
	if !ok {
		_ = jsTry(func() { ms.Call("setPositionState") })
		return
	}
	_ = jsTry(func() {
		ms.Call("setPositionState", map[string]any{
			"duration":     dur,
			"playbackRate": rate,
			"position":     pos,
		})
	})
}

func (n *webNowPlaying) syncActionHandlers(s *surface, ms js.Value, update *driver.NowPlayingUpdate) {
	enabled := mediaSessionEnabledActions(update)
	for _, action := range mediaSessionActions {
		want := enabled[action]
		existing, has := n.handlers[action]
		if !want {
			if has {
				_ = jsTry(func() { ms.Call("setActionHandler", action, js.Null()) })
				existing.Release()
				delete(n.handlers, action)
			}
			continue
		}
		if has {
			continue
		}
		act := action
		fn := js.FuncOf(func(_ js.Value, args []js.Value) any {
			if s.closed || s.nowPlaying != n || s.engine == nil || n.update == nil {
				return nil
			}
			var seekTime, seekOffset float64
			var hasSeekTime, hasSeekOffset bool
			if len(args) > 0 && args[0].Type() == js.TypeObject && !args[0].IsNull() {
				details := args[0]
				if v := details.Get("seekTime"); v.Type() == js.TypeNumber {
					seekTime, hasSeekTime = v.Float(), true
				}
				if v := details.Get("seekOffset"); v.Type() == js.TypeNumber {
					seekOffset, hasSeekOffset = v.Float(), true
				}
			}
			if cmd, ok := mediaSessionActionCommand(n.update, act, seekTime, hasSeekTime, seekOffset, hasSeekOffset, time.Now()); ok {
				s.engine.Dispatch(driver.Event{
					Kind:  driver.EventMediaCommand,
					Count: n.revision,
					Data:  cmd,
				})
			}
			return nil
		})
		if err := jsTry(func() { ms.Call("setActionHandler", act, fn) }); err != nil {
			fn.Release()
			continue
		}
		n.handlers[act] = fn
	}
}
