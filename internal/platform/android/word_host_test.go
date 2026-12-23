//go:build android || nsgoandroidhost

package android

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestSurfaceAndOverlayWordBreakerFeatureGating(t *testing.T) {
	var rpcCalls atomic.Int32
	var s surface
	s.textRPC = newTextRPC(func(payload []byte, _ time.Time) error {
		rpcCalls.Add(1)
		r := reader{buf: payload}
		id, kind := r.u64(), r.byte()
		if kind != textWordBreak {
			t.Errorf("kind = %d, want textWordBreak (%d)", kind, textWordBreak)
		}
		seg := r.str()
		if seg != "我们明天" {
			t.Errorf("segment = %q, want 我们明天", seg)
		}
		s.textRPC.complete(id, kind, textReply{data: encodeWordBreakReply([]int{0, 2, 4})})
		return nil
	})
	defer s.textRPC.close()

	// Without featWordBreak (older prebuilt classes.dex), Go must not send textWordBreak.
	if start, end := s.WordRange("我们明天", 0); start != 0 || end != 1 {
		t.Fatalf("legacy fallback WordRange = (%d, %d), want (0, 1)", start, end)
	}
	if rpcCalls.Load() != 0 {
		t.Fatalf("sent %d word break RPCs without featWordBreak, want 0", rpcCalls.Load())
	}

	// Once featWordBreak is negotiated, both *surface and *overlay use Java's boundaries.
	s.protocolFeatures.Store(featWordBreak)
	if start, end := s.WordRange("我们明天", 0); start != 0 || end != 2 {
		t.Fatalf("surface WordRange = (%d, %d), want (0, 2)", start, end)
	}
	o := &overlay{s: &s}
	if got := o.NextWord("我们明天", 0, 1); got != 2 {
		t.Fatalf("overlay NextWord = %d, want 2", got)
	}
	if rpcCalls.Load() != 1 {
		t.Fatalf("rpcCalls = %d, want 1 (second query served from cache)", rpcCalls.Load())
	}
}
