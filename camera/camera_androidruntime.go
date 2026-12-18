//go:build (android || nsgoandroidhost) && !nsgotui

package camera

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const androidFrameQueueCap = 2

type androidCameraStream struct {
	id         uint32
	reqID      uint32
	opts       Options
	onFrame    func(Frame)
	done       func(error)
	stopped    atomic.Bool
	finishOnce sync.Once

	queueMu sync.Mutex
	queue   []Frame
	notify  chan struct{}
	stopCh  chan struct{}

	tsMu        sync.Mutex
	hasFirstPTS bool
	firstPTS    time.Duration
}

func (s *androidCameraStream) finish(err error) {
	s.finishOnce.Do(func() {
		if s.done != nil {
			s.done(err)
		}
	})
}

func (s *androidCameraStream) stop() {
	if !s.stopped.CompareAndSwap(false, true) {
		return
	}
	androidCam.mu.Lock()
	delete(androidCam.streams, s.id)
	androidCam.mu.Unlock()
	close(s.stopCh)
	driver.SendCamera(encodeAndroidStopCmd(s.id))
	s.finish(nil)
}

func (s *androidCameraStream) enqueueFrame(f Frame) {
	if s.stopped.Load() {
		return
	}
	s.tsMu.Lock()
	var rel time.Duration
	if !s.hasFirstPTS {
		s.hasFirstPTS = true
		s.firstPTS = f.Timestamp
	} else if f.Timestamp > s.firstPTS {
		rel = f.Timestamp - s.firstPTS
	}
	s.tsMu.Unlock()
	f.Timestamp = rel

	dropped := false
	s.queueMu.Lock()
	if len(s.queue) >= androidFrameQueueCap {
		// Drop the oldest queued frame so the caller always receives recent frames with bounded memory.
		copy(s.queue, s.queue[1:])
		s.queue[len(s.queue)-1] = f
		dropped = true
	} else {
		s.queue = append(s.queue, f)
	}
	s.queueMu.Unlock()

	if dropped {
		// Return credit immediately for the dropped frame so the Java credit window never stalls.
		driver.SendCamera(encodeAndroidCreditCmd(s.id, 1))
	}
	select {
	case s.notify <- struct{}{}:
	default:
	}
}

func (s *androidCameraStream) deliverLoop() {
	for {
		select {
		case <-s.stopCh:
			return
		case <-s.notify:
			for {
				if s.stopped.Load() {
					return
				}
				s.queueMu.Lock()
				if len(s.queue) == 0 {
					s.queueMu.Unlock()
					break
				}
				f := s.queue[0]
				copy(s.queue, s.queue[1:])
				s.queue = s.queue[:len(s.queue)-1]
				s.queueMu.Unlock()

				if s.opts.Format != FormatAny && f.Format != s.opts.Format {
					f = convertFrame(f, s.opts.Format)
				}
				if s.onFrame != nil && !s.stopped.Load() {
					s.onFrame(f)
				}
				if !s.stopped.Load() {
					driver.SendCamera(encodeAndroidCreditCmd(s.id, 1))
				}
			}
		}
	}
}

var androidCam struct {
	hearOnce   sync.Once
	mu         sync.Mutex
	nextReq    uint32
	nextStream uint32
	lists      map[uint32]func([]Device, error)
	streams    map[uint32]*androidCameraStream
}

func ensureAndroidCameraHeard() {
	androidCam.hearOnce.Do(func() {
		androidCam.mu.Lock()
		androidCam.lists = map[uint32]func([]Device, error){}
		androidCam.streams = map[uint32]*androidCameraStream{}
		androidCam.mu.Unlock()
		driver.HearCamera(handleAndroidCameraReport)
	})
}

func handleAndroidCameraReport(payload []byte) {
	if len(payload) == 0 {
		return
	}
	switch payload[0] {
	case androidCamRepDevices:
		rep, ok := decodeAndroidDevicesReport(payload)
		if !ok {
			return
		}
		androidCam.mu.Lock()
		cb := androidCam.lists[rep.reqID]
		delete(androidCam.lists, rep.reqID)
		androidCam.mu.Unlock()
		if cb != nil {
			if err := mapAndroidCamError(rep.errCode, rep.errMsg); err != nil {
				cb(nil, err)
			} else {
				cb(rep.devices, nil)
			}
		}

	case androidCamRepStarted:
		rep, ok := decodeAndroidStartedReport(payload)
		if !ok {
			return
		}
		if rep.errCode == androidCamErrOK {
			return
		}
		androidCam.mu.Lock()
		s := androidCam.streams[rep.streamID]
		if s != nil {
			delete(androidCam.streams, rep.streamID)
		}
		androidCam.mu.Unlock()
		if s != nil && s.stopped.CompareAndSwap(false, true) {
			close(s.stopCh)
			s.finish(mapAndroidCamError(rep.errCode, rep.errMsg))
		}

	case androidCamRepFrame:
		rep, ok := decodeAndroidFrameReport(payload)
		if !ok {
			return
		}
		androidCam.mu.Lock()
		s := androidCam.streams[rep.streamID]
		androidCam.mu.Unlock()
		if s != nil {
			s.enqueueFrame(rep.frame)
		}

	case androidCamRepEnded:
		rep, ok := decodeAndroidEndedReport(payload)
		if !ok {
			return
		}
		androidCam.mu.Lock()
		s := androidCam.streams[rep.streamID]
		if s != nil {
			delete(androidCam.streams, rep.streamID)
		}
		androidCam.mu.Unlock()
		if s != nil && s.stopped.CompareAndSwap(false, true) {
			close(s.stopCh)
			err := mapAndroidCamError(rep.errCode, rep.errMsg)
			if err == nil {
				err = ErrInterrupted
			}
			s.finish(err)
		}
	}
}

func platformSupported() bool {
	return driver.CameraConnected()
}

func platformDevices(done func([]Device, error)) {
	if !driver.CameraConnected() {
		done(nil, ErrUnsupported)
		return
	}
	ensureAndroidCameraHeard()
	androidCam.mu.Lock()
	androidCam.nextReq++
	reqID := androidCam.nextReq
	androidCam.lists[reqID] = done
	androidCam.mu.Unlock()
	driver.SendCamera(encodeAndroidListCmd(reqID))
}

func platformFrames(o Options, frame func(Frame), done func(error)) (stop func()) {
	if !driver.CameraConnected() {
		done(ErrUnsupported)
		return func() {}
	}
	ensureAndroidCameraHeard()
	androidCam.mu.Lock()
	androidCam.nextReq++
	reqID := androidCam.nextReq
	androidCam.nextStream++
	streamID := androidCam.nextStream
	s := &androidCameraStream{
		id:      streamID,
		reqID:   reqID,
		opts:    o,
		onFrame: frame,
		done:    done,
		notify:  make(chan struct{}, 1),
		stopCh:  make(chan struct{}),
	}
	androidCam.streams[streamID] = s
	androidCam.mu.Unlock()

	go s.deliverLoop()
	driver.SendCamera(encodeAndroidStartCmd(streamID, reqID, o))
	return s.stop
}
