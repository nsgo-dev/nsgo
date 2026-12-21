//go:build darwin

package apple

import (
	"context"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

const (
	playbackPlaying = 1 // MPNowPlayingPlaybackState
	playbackPaused  = 2
	playbackStopped = 3
)

type nowPlayingKeys struct {
	title, artist, album, artwork, duration, elapsed, rate, live objc.ID
}

type mediaPlayer struct {
	info, commands, artworkClass objc.ID
	hasPlaybackState             bool
	key                          nowPlayingKeys
}

var (
	loadMediaPlayerOnce sync.Once
	loadMediaPlayerVal  mediaPlayer
)

func loadMediaPlayer() mediaPlayer {
	loadMediaPlayerOnce.Do(func() {
		loadMediaPlayerVal = func() mediaPlayer {
			lib, err := loadOptional("/System/Library/Frameworks/MediaPlayer.framework/MediaPlayer")
			if err != nil {
				return mediaPlayer{}
			}
			key := func(name string) objc.ID {
				addr, err := purego.Dlsym(lib, name)
				if err != nil {
					return 0
				}
				return **(**objc.ID)(unsafe.Pointer(&addr))
			}
			info := ffi.GetID(objc.ID(Class("MPNowPlayingInfoCenter")), sel("defaultCenter"))
			commands := ffi.GetID(objc.ID(Class("MPRemoteCommandCenter")), sel("sharedCommandCenter"))
			return mediaPlayer{
				info:             info,
				commands:         commands,
				artworkClass:     objc.ID(Class("MPMediaItemArtwork")),
				hasPlaybackState: info != 0 && ffi.GetBoolOfSel(info, sel("respondsToSelector:"), sel("setPlaybackState:")),
				key: nowPlayingKeys{
					title:    key("MPMediaItemPropertyTitle"),
					artist:   key("MPMediaItemPropertyArtist"),
					album:    key("MPMediaItemPropertyAlbumTitle"),
					artwork:  key("MPMediaItemPropertyArtwork"),
					duration: key("MPMediaItemPropertyPlaybackDuration"),
					elapsed:  key("MPNowPlayingInfoPropertyElapsedPlaybackTime"),
					rate:     key("MPNowPlayingInfoPropertyPlaybackRate"),
					live:     key("MPNowPlayingInfoPropertyIsLiveStream"),
				},
			}
		}()
	})
	return loadMediaPlayerVal
}

type mediaControl struct {
	kind       driver.MediaCommandKind
	command    objc.ID
	token      objc.ID
	wasEnabled bool
}

// The system has one default info center and one command center per
// process, shared by all surfaces and controlled AVPlayer views/controllers.
// Only the current owner can clear them. The main thread owns the publication.
var nowPlaying nowPlayingState

type nowPlayingState struct {
	owner    any
	update   *driver.NowPlayingUpdate
	input    *mediaInput
	controls []mediaControl
	artwork  objc.ID
	cancel   context.CancelFunc
}

type mediaInput struct {
	revision uint32
	dispatch func(driver.Event)
	active   atomic.Bool
}

func (m *mediaInput) send(command driver.MediaCommand) bool {
	if !m.active.Load() || m.dispatch == nil {
		return false
	}
	m.dispatch(driver.Event{Kind: driver.EventMediaCommand, Count: m.revision, Data: command})
	return true
}

// SetNowPlaying publishes update for owner through MediaPlayer, or clears
// owner's publication when update is nil. Must run on the main thread.
func SetNowPlaying(owner any, revision uint32, update *driver.NowPlayingUpdate, dispatch func(driver.Event)) {
	if owner == nil {
		return
	}
	if update == nil {
		ClearNowPlaying(owner)
		return
	}
	p := loadMediaPlayer()
	if p.info == 0 {
		return
	}
	first := nowPlaying.owner == nil
	sameOwner := nowPlaying.owner == owner
	sameMedia := sameOwner && nowPlaying.update.At == update.At
	sameArtwork := sameOwner && sameArtworkSource(nowPlaying.update.Info.Artwork, update.Info.Artwork)
	if first {
		SetManualNowPlaying(true)
		nowPlaying.controls = p.mediaControls()
	}
	nowPlaying.removeTargets()
	nowPlaying.owner, nowPlaying.update = owner, update
	input := &mediaInput{revision: revision, dispatch: dispatch}
	input.active.Store(true)
	nowPlaying.input = input
	for i := range nowPlaying.controls {
		control := &nowPlaying.controls[i]
		enabled := control.kind != 0 && update.HandlesCommands && slices.Contains(update.Info.Commands, control.kind)
		if enabled {
			control.token = addMediaTarget(control.command, control.kind, input)
			enabled = control.token != 0
		}
		ffi.SendBool(control.command, sel("setEnabled:"), enabled)
	}
	if sameMedia {
		return
	}
	if !sameArtwork {
		nowPlaying.releaseArtwork()
	}
	p.publish(update, nowPlaying.artwork)
	if src := update.Info.Artwork; src != nil && nowPlaying.artwork == 0 && nowPlaying.cancel == nil {
		ctx, cancel := context.WithCancel(context.Background())
		nowPlaying.cancel = cancel
		go func() {
			image, size := LoadStillImage(ctx, *src)
			OnMain(func() {
				if ctx.Err() != nil || nowPlaying.update == nil {
					Release(image)
					return
				}
				nowPlaying.cancel = nil
				cancel()
				if image != 0 {
					nowPlaying.artwork = p.newArtwork(image, size)
					p.publish(nowPlaying.update, nowPlaying.artwork)
				}
			})
		}()
	}
}

// ClearNowPlaying removes owner's Now Playing publication and restores remote
// command targets if owner currently owns the system's centers. Must run on
// the main thread.
func ClearNowPlaying(owner any) {
	if owner == nil || nowPlaying.owner != owner {
		return
	}
	nowPlaying.removeTargets()
	for _, control := range nowPlaying.controls {
		ffi.SendBool(control.command, sel("setEnabled:"), control.wasEnabled)
	}
	p := loadMediaPlayer()
	if p.info != 0 {
		ffi.SendID(p.info, sel("setNowPlayingInfo:"), objc.ID(0))
		if p.hasPlaybackState {
			ffi.SendUint(p.info, sel("setPlaybackState:"), uint(playbackStopped))
		}
	}
	nowPlaying.releaseArtwork()
	nowPlaying.owner, nowPlaying.update, nowPlaying.input, nowPlaying.controls = nil, nil, nil, nil
	SetManualNowPlaying(false)
}

// SendMediaCommand delivers command to owner's active publication when its
// revision matches. Must run on the main thread.
func SendMediaCommand(owner any, revision uint32, command driver.MediaCommand) bool {
	if nowPlaying.owner == owner && nowPlaying.input != nil && nowPlaying.input.revision == revision {
		return nowPlaying.input.send(command)
	}
	return false
}

// The engine copies the artwork on each publication, so compare its content.
func sameArtworkSource(a, b *driver.ImageSource) bool {
	if a == b {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Pixels != nil || b.Pixels != nil {
		return a.Pixels != nil && b.Pixels != nil &&
			a.Pixels.Rect == b.Pixels.Rect && slices.Equal(a.Pixels.Pix, b.Pixels.Pix)
	}
	return a.URI == b.URI && driver.SameImageHeaders(a.Headers, b.Headers) && slices.Equal(a.Data, b.Data)
}

func nowPlayingElapsed(update *driver.NowPlayingUpdate, now time.Time) float64 {
	m := update.Info
	elapsed := max(0, m.Position.Seconds()+now.Sub(update.At).Seconds()*float64(m.Rate))
	if m.Duration > 0 {
		elapsed = min(elapsed, m.Duration.Seconds())
	}
	return elapsed
}

func (n *nowPlayingState) removeTargets() {
	if n.input != nil {
		n.input.active.Store(false)
	}
	for i := range n.controls {
		control := &n.controls[i]
		if control.token != 0 {
			ffi.SendID(control.command, sel("removeTarget:"), control.token)
			ffi.Send(control.token, selRelease)
			control.token = 0
		}
	}
}

func (n *nowPlayingState) releaseArtwork() {
	if n.cancel != nil {
		n.cancel()
		n.cancel = nil
	}
	if n.artwork != 0 {
		ffi.Send(n.artwork, selRelease)
		n.artwork = 0
	}
}

func (p mediaPlayer) mediaControls() []mediaControl {
	if p.commands == 0 {
		return nil
	}
	var controls []mediaControl
	for _, entry := range []struct {
		name string
		kind driver.MediaCommandKind
	}{
		{"playCommand", driver.MediaPlay},
		{"pauseCommand", driver.MediaPause},
		{"togglePlayPauseCommand", driver.MediaTogglePlayPause},
		{"stopCommand", driver.MediaStop},
		{"nextTrackCommand", driver.MediaNext},
		{"previousTrackCommand", driver.MediaPrevious},
		{"changePlaybackPositionCommand", driver.MediaSeek},
		{"skipForwardCommand", driver.MediaSkipForward},
		{"skipBackwardCommand", driver.MediaSkipBackward},
		{"enableLanguageOptionCommand", 0},
		{"disableLanguageOptionCommand", 0},
		{"changePlaybackRateCommand", 0},
		{"changeRepeatModeCommand", 0},
		{"changeShuffleModeCommand", 0},
		{"seekForwardCommand", 0},
		{"seekBackwardCommand", 0},
		{"ratingCommand", 0},
		{"likeCommand", 0},
		{"dislikeCommand", 0},
		{"bookmarkCommand", 0},
	} {
		s := sel(entry.name)
		if !ffi.GetBoolOfSel(p.commands, sel("respondsToSelector:"), s) {
			continue
		}
		if command := ffi.GetID(p.commands, s); command != 0 {
			controls = append(controls, mediaControl{
				kind: entry.kind, command: command, wasEnabled: ffi.GetBool(command, sel("isEnabled")),
			})
		}
	}
	return controls
}

func addMediaTarget(command objc.ID, kind driver.MediaCommandKind, input *mediaInput) objc.ID {
	const success, commandFailed = 0, 200 // MPRemoteCommandHandlerStatus
	block := objcblock.New(func(_ objc.Block, event objc.ID) int {
		request := driver.MediaCommand{Kind: kind}
		if kind == driver.MediaSeek {
			seconds := ffi.GetFloat(event, sel("positionTime"))
			if math.IsNaN(seconds) || seconds < 0 || seconds >= float64(math.MaxInt64)/float64(time.Second) {
				return commandFailed
			}
			request.Position = time.Duration(seconds * float64(time.Second))
		}
		if input.send(request) {
			return success
		}
		return commandFailed
	})
	defer ffi.BlockRelease(block)
	return ffi.GetID(ffi.GetIDOfBlock(command, sel("addTargetWithHandler:"), block), sel("retain"))
}

func (p mediaPlayer) publish(update *driver.NowPlayingUpdate, artwork objc.ID) {
	m := update.Info
	dict := ffi.GetID(objc.ID(Class("NSMutableDictionary")), sel("dictionary"))
	set := func(key, value objc.ID) {
		if key != 0 && value != 0 {
			ffi.SendIDID(dict, sel("setObject:forKey:"), value, key)
		}
	}
	number := func(n float64) objc.ID {
		return ffi.GetIDOfFloat(objc.ID(Class("NSNumber")), sel("numberWithDouble:"), n)
	}
	set(p.key.title, NSString(m.Title))
	set(p.key.artist, NSString(m.Artist))
	set(p.key.album, NSString(m.Album))
	set(p.key.artwork, artwork)
	elapsed := nowPlayingElapsed(update, time.Now())
	if m.Duration > 0 {
		set(p.key.duration, number(m.Duration.Seconds()))
	} else {
		set(p.key.live, ffi.GetIDOfBool(objc.ID(Class("NSNumber")), sel("numberWithBool:"), true))
	}
	set(p.key.elapsed, number(elapsed))
	set(p.key.rate, number(float64(m.Rate)))
	ffi.SendID(p.info, sel("setNowPlayingInfo:"), dict)
	if p.hasPlaybackState {
		state := playbackPaused
		if m.Rate != 0 {
			state = playbackPlaying
		}
		ffi.SendUint(p.info, sel("setPlaybackState:"), uint(state))
	}
}

// newArtwork takes ownership of image. The system can copy the request
// block or keep the artwork after the next publication.
func (p mediaPlayer) newArtwork(image uintptr, size CGSize) objc.ID {
	if p.artworkClass == 0 {
		Release(image)
		return 0
	}
	block := objcblock.NewWithCleanup(func(_ objc.Block, requested CGSize) objc.ID {
		return artworkImage(image, size, requested)
	}, func() { Release(image) })
	defer ffi.BlockRelease(block)
	return ffi.GetIDOfSizeBlock(ffi.GetID(p.artworkClass, sel("alloc")), sel("initWithBoundsSize:requestHandler:"), size, block)
}
