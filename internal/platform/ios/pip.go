//go:build ios

package ios

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Associate videos after a mount batch has inserted, moved or removed both ends of the relationship. UIView ancestry includes a view's clipping holder.
func (s *surface) updatePictureInPictureVideos() {
	for _, video := range s.videos {
		var owner *apple.PictureInPicture
		for _, root := range s.pips {
			if root.pip.Layer() != 0 && ffi.GetBoolOfID(video.native, sel("isDescendantOfView:"), root.native) {
				owner = root.pip
				break
			}
		}
		video.video.SetPictureInPictureOwner(owner, s.wakePictureInPictures)
	}
}

// dirtyPictureInPictures schedules snapshots after tree changes, animation steps and image loads, including ones that need no engine commit.
func (s *surface) dirtyPictureInPictures() {
	for _, v := range s.pips {
		v.pip.Dirty()
	}
	s.wakePictureInPictures()
}

func (s *surface) wakePictureInPictures() {
	if s.closed || len(s.pips) == 0 {
		return
	}
	lifecycle := appLifecycle()
	for _, v := range s.pips {
		switch choosePiPWake(s.closed, lifecycle, v.pip.Layer() != 0, v.pip.ContinuesInBackground()) {
		case pipWakeDisplayLink:
			s.pipFramePending = true
			s.startTicking()
			return
		case pipWakeBackgroundTimer:
			s.schedulePictureInPictureFrame(pipBackgroundFrameInterval)
			return
		}
	}
}

// UIKit stops its display link in the background. An active PiP session uses a single pending timer to read video frames while the app can run.
func (s *surface) schedulePictureInPictureFrame(delay time.Duration) {
	if s.pipTimer != nil {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(delay, func() {
		apple.OnMain(func() {
			if s.pipTimer != timer {
				return
			}
			s.pipTimer = nil
			start := time.Now()
			if appLifecycle() == driver.LifecycleBackground && s.drawPictureInPictures() {
				s.schedulePictureInPictureFrame(nextPiPBackgroundDelay(time.Since(start)))
			}
		})
	})
	s.pipTimer = timer
}

func (s *surface) stopPictureInPictureTimer() {
	if s.pipTimer != nil {
		s.pipTimer.Stop()
		s.pipTimer = nil
	}
}

// drawPictureInPictures retains one pending frame under back-pressure.
func (s *surface) drawPictureInPictures() bool {
	if len(s.pips) == 0 {
		return false
	}
	background := appLifecycle() == driver.LifecycleBackground
	pending := false
	for _, v := range s.videos {
		if v.video.UpdatePictureInPictureFrame(background) {
			pending = true
		}
	}
	for _, v := range s.pips {
		if background && !v.pip.ContinuesInBackground() {
			continue
		}
		if v.pip.DrawFrame(ffi.GetID(v.native, selLayer), float64(s.env.PixelRatio)) {
			pending = true
		}
	}
	return pending
}
