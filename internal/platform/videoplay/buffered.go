package videoplay

import (
	"math"
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TimeRange is one buffered interval [Start, End] along a video's timeline.
type TimeRange struct {
	Start, End time.Duration
}

// SecondsRange converts floating-point seconds from platform media APIs into a
// valid TimeRange, rejecting NaN, infinities, out-of-bounds values and inverted
// intervals.
func SecondsRange(start, end float64) (TimeRange, bool) {
	if math.IsNaN(start) || math.IsInf(start, 0) || math.IsNaN(end) || math.IsInf(end, 0) {
		return TimeRange{}, false
	}
	if start > 1e12 || end > 1e12 || end < start {
		return TimeRange{}, false
	}
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = 0
	}
	if end < start {
		return TimeRange{}, false
	}
	return TimeRange{
		Start: time.Duration(start * float64(time.Second)),
		End:   time.Duration(end * float64(time.Second)),
	}, true
}

// PercentRange converts an integer percentage interval [start, stop] scaled by
// maxPercent (such as GStreamer's GST_FORMAT_PERCENT with maxPercent=1_000_000)
// into a TimeRange along duration. It returns false when duration <= 0,
// maxPercent <= 0, or the interval is invalid.
func PercentRange(start, stop, maxPercent int64, duration time.Duration) (TimeRange, bool) {
	if duration <= 0 || maxPercent <= 0 || start < 0 || stop < start {
		return TimeRange{}, false
	}
	start = min(start, maxPercent)
	stop = min(stop, maxPercent)
	return TimeRange{
		Start: time.Duration(math.Round(float64(duration) * float64(start) / float64(maxPercent))),
		End:   time.Duration(math.Round(float64(duration) * float64(stop) / float64(maxPercent))),
	}, true
}

// firstFrameStartTolerance lets a paused video at position 0 match a buffered
// range whose first keyframe PTS starts slightly past 0 (common in MP4/HLS
// edit lists), while still rejecting ranges far ahead of 0.
const firstFrameStartTolerance = 100 * time.Millisecond

// RangeEnd computes the contiguous buffered end position covering position from
// ranges, clamped to duration when duration > 0.
//
// It returns (0, false) when ranges has no valid intervals (unknown / no
// estimate). When ranges is non-empty:
//   - overlapping and contiguous ranges are merged;
//   - if a merged range covers position (or begins within 100ms of 0 when
//     position == 0), its End is returned with ok=true;
//   - otherwise (position lies in an unbuffered region), (0, true) is returned
//     so custom seek bars distinguish "0 buffered at current position" from
//     "unknown".
func RangeEnd(ranges []TimeRange, position, duration time.Duration) (buffered time.Duration, ok bool) {
	if len(ranges) == 0 {
		return 0, false
	}
	duration = max(duration, 0)
	valid := make([]TimeRange, 0, len(ranges))
	for _, r := range ranges {
		if r.End < r.Start {
			continue
		}
		start := max(r.Start, 0)
		end := max(r.End, 0)
		if duration > 0 {
			start = min(start, duration)
			end = min(end, duration)
		}
		if end < start {
			continue
		}
		valid = append(valid, TimeRange{Start: start, End: end})
	}
	if len(valid) == 0 {
		return 0, false
	}
	slices.SortFunc(valid, func(a, b TimeRange) int {
		if a.Start != b.Start {
			if a.Start < b.Start {
				return -1
			}
			return 1
		}
		if a.End < b.End {
			return -1
		}
		if a.End > b.End {
			return 1
		}
		return 0
	})
	merged := valid[:0]
	for _, r := range valid {
		if len(merged) == 0 || r.Start > merged[len(merged)-1].End {
			merged = append(merged, r)
		} else if r.End > merged[len(merged)-1].End {
			merged[len(merged)-1].End = r.End
		}
	}

	pos := max(position, 0)
	if duration > 0 {
		pos = min(pos, duration)
	}
	for _, r := range merged {
		if r.Start <= pos && pos <= r.End {
			return r.End, true
		}
	}
	if pos == 0 && merged[0].Start > 0 && merged[0].Start <= firstFrameStartTolerance {
		return merged[0].End, true
	}
	return 0, true
}

// BufferedState tracks the last EventBuffered reported for a video so backends
// normalize ranges/percentages identically, reset to unknown on source change,
// and suppress redundant unchanged callbacks.
type BufferedState struct {
	known    bool
	buffered time.Duration
	duration time.Duration
	fraction float32
}

// UpdateRanges selects the buffered end covering position from ranges and
// returns an EventBuffered when the normalized state changed.
func (s *BufferedState) UpdateRanges(ranges []TimeRange, position, duration time.Duration) (driver.Event, bool) {
	buffered, ok := RangeEnd(ranges, position, duration)
	if !ok {
		return s.Reset()
	}
	return s.UpdatePosition(buffered, duration)
}

// UpdatePosition records a known buffered position along duration and returns
// an EventBuffered when the normalized state changed.
func (s *BufferedState) UpdatePosition(buffered, duration time.Duration) (driver.Event, bool) {
	duration = max(duration, 0)
	buffered = max(buffered, 0)
	var fraction float32
	if duration > 0 {
		buffered = min(buffered, duration)
		fraction = float32(float64(buffered) / float64(duration))
		if fraction < 0 || fraction != fraction {
			fraction = 0
		} else if fraction > 1 {
			fraction = 1
		}
	}
	return s.commit(true, buffered, duration, fraction)
}

// UpdateFraction records a known buffered fraction in [0, 1] (deriving Buffered
// when duration > 0). Negative or NaN fractions reset to unknown.
func (s *BufferedState) UpdateFraction(fraction float32, duration time.Duration) (driver.Event, bool) {
	if fraction != fraction || fraction < 0 {
		return s.Reset()
	}
	if fraction > 1 {
		fraction = 1
	}
	duration = max(duration, 0)
	var buffered time.Duration
	if duration > 0 {
		scaled := math.Round(float64(fraction)*1e6) / 1e6
		buffered = min(max(time.Duration(math.Round(float64(duration)*scaled)), 0), duration)
	}
	return s.commit(true, buffered, duration, fraction)
}

// UpdatePercent records an integer percentage in [0, 100] (such as Android's
// MediaPlayer.OnBufferingUpdateListener). Negative values reset to unknown.
func (s *BufferedState) UpdatePercent(percent int, duration time.Duration) (driver.Event, bool) {
	if percent < 0 {
		return s.Reset()
	}
	if percent > 100 {
		percent = 100
	}
	duration = max(duration, 0)
	fraction := float32(percent) / 100
	var buffered time.Duration
	if duration > 0 {
		buffered = min(max(time.Duration(math.Round(float64(duration)*float64(percent)/100)), 0), duration)
	}
	return s.commit(true, buffered, duration, fraction)
}

// Reset transitions a previously known buffered state back to unknown,
// returning an EventBuffered with HasValue=false only if a known state was
// previously reported.
func (s *BufferedState) Reset() (driver.Event, bool) {
	return s.commit(false, 0, 0, 0)
}

func (s *BufferedState) commit(known bool, buffered, duration time.Duration, fraction float32) (driver.Event, bool) {
	if s.known == known && s.buffered == buffered && s.duration == duration && s.fraction == fraction {
		return driver.Event{}, false
	}
	s.known = known
	s.buffered = buffered
	s.duration = duration
	s.fraction = fraction
	return driver.Event{
		Kind:     driver.EventBuffered,
		Time:     buffered,
		Duration: duration,
		Value:    fraction,
		HasValue: known,
	}, true
}
