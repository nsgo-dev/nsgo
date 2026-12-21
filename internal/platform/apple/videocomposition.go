//go:build darwin

package apple

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

type assetTrackResult struct {
	track objc.ID // retained by the receiver
	err   error
}

// loadAssetTrack starts loading the asset's first track of kind, which is
// the AVFoundation media-type code. The caller retains the asset.
func loadAssetTrack(asset objc.ID, kind string) <-chan assetTrackResult {
	result := make(chan assetTrackResult, 1)
	keys := ffi.GetIDOfID(objc.ID(Class("NSArray")), sel("arrayWithObject:"), NSString("tracks"))
	callback := objcblock.New(func(objc.Block) {
		var failure objc.ID
		const loaded = 2 // AVKeyValueStatusLoaded
		status := ffi.GetIntOfIDPtr(asset, sel("statusOfValueForKey:error:"), NSString("tracks"), unsafe.Pointer(&failure))
		if status != loaded {
			message := "cannot load the asset's tracks"
			if failure != 0 {
				message = GoString(ffi.GetID(failure, sel("localizedDescription")))
			}
			result <- assetTrackResult{err: errors.New(message)}
			return
		}
		tracks := ffi.GetIDOfID(asset, sel("tracksWithMediaType:"), NSString(kind))
		if ffi.GetUint(tracks, sel("count")) == 0 {
			result <- assetTrackResult{err: errors.New("no matching track")}
			return
		}
		result <- assetTrackResult{track: ffi.GetID(ffi.GetIDOfUint(tracks, sel("objectAtIndex:"), uint(0)), sel("retain"))}
	})
	ffi.SendIDBlock(asset, sel("loadValuesAsynchronouslyForKeys:completionHandler:"), keys, callback)
	ffi.BlockRelease(callback)
	return result
}

// composeVideoAndAudio starts both asset loads before returning their
// cancellation function. A worker assembles the tracks once they are ready.
func composeVideoAndAudio(video, audio objc.ID, done func(objc.ID, error)) (cancel func()) {
	ffi.Send(video, sel("retain"))
	ffi.Send(audio, sel("retain"))
	v, a := loadAssetTrack(video, "vide"), loadAssetTrack(audio, "soun")
	go func() {
		picture, sound := <-v, <-a
		withPool(func() {
			defer ffi.Send(picture.track, sel("release"))
			defer ffi.Send(sound.track, sel("release"))
			composition, err := combineTracks(picture, sound)
			OnMain(func() {
				defer ffi.Send(video, sel("release"))
				defer ffi.Send(audio, sel("release"))
				defer ffi.Send(composition, sel("release"))
				done(composition, err)
			})
		})
	}()
	return func() {
		ffi.Send(video, sel("cancelLoading"))
		ffi.Send(audio, sel("cancelLoading"))
	}
}

// combineTracks starts the two media tracks at zero and keeps the picture's
// duration. AVPlayer can seek them through its one composition timeline.
func combineTracks(video, audio assetTrackResult) (objc.ID, error) {
	if video.err != nil {
		return 0, fmt.Errorf("the video track: %w", video.err)
	}
	if audio.err != nil {
		return 0, fmt.Errorf("the separate audio track: %w", audio.err)
	}
	picture := getCmTimeRange(video.track, sel("timeRange"))
	sound := getCmTimeRange(audio.track, sel("timeRange"))
	if cmDuration(picture.Duration) <= 0 || cmDuration(sound.Duration) <= 0 {
		return 0, errors.New("separate audio needs tracks with finite durations")
	}
	if cmDuration(sound.Duration) > cmDuration(picture.Duration) {
		sound.Duration = picture.Duration
	}
	composition := ffi.GetID(objc.ID(Class("AVMutableComposition")), sel("composition"))
	add := func(kind string, from objc.ID, r cmTimeRange) (objc.ID, error) {
		track := ffi.GetIDOfIDInt(composition, sel("addMutableTrackWithMediaType:preferredTrackID:"), NSString(kind), 0)
		var failure objc.ID
		ok := getBoolOfCmTimeRangeIDCmTimePtr(track, sel("insertTimeRange:ofTrack:atTime:error:"), r, from, cmTimeOf(0), unsafe.Pointer(&failure))
		if !ok {
			if failure != 0 {
				return 0, errors.New(GoString(ffi.GetID(failure, sel("localizedDescription"))))
			}
			return 0, errors.New("cannot insert the track")
		}
		return track, nil
	}
	videoTrack, err := add("vide", video.track, picture)
	if err != nil {
		return 0, fmt.Errorf("the video track: %w", err)
	}
	sendAffine(videoTrack, sel("setPreferredTransform:"), getAffine(video.track, sel("preferredTransform")))
	if _, err := add("soun", audio.track, sound); err != nil {
		return 0, fmt.Errorf("the separate audio track: %w", err)
	}
	return ffi.GetID(composition, sel("retain")), nil
}
