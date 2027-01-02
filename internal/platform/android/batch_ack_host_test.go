//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

type decodedTestBatch struct {
	surface uint32
	root    uint32
	kinds   []driver.ItemKind
	counts  []uint32
	ackSeq  uint64
}

// decodeTestBatch parses a msgBatch payload written by s.mount for the item
// kinds exercised by batch-ack regression tests.
func decodeTestBatch(t *testing.T, payload []byte) decodedTestBatch {
	t.Helper()
	r := reader{buf: payload}
	out := decodedTestBatch{
		surface: r.u32(),
		root:    r.u32(),
	}
	if r.byte() != 0 {
		t.Fatalf("unexpected batch-level layout animation in test batch")
	}
	if r.byte() != 0 {
		for range 2 {
			n := int(r.u32())
			r.buf = r.buf[n:]
		}
	}
	count := int(r.u32())
	for range count {
		kind := driver.ItemKind(r.byte())
		_ = r.u32() // node ID
		out.kinds = append(out.kinds, kind)
		switch kind {
		case driver.ItemCreate:
			_ = r.byte()
			out.counts = append(out.counts, 0)
		case driver.ItemInsert:
			_, _ = r.u32(), r.u32()
			out.counts = append(out.counts, 0)
		case driver.ItemDelete:
			out.counts = append(out.counts, 0)
		case driver.ItemFrame:
			for range 4 {
				_ = r.points()
			}
			_ = r.byte()
			out.counts = append(out.counts, 0)
		case driver.ItemDirection:
			_ = r.byte()
			words := int(r.u32())
			for range words {
				_ = r.str()
			}
			_ = r.str()
			out.counts = append(out.counts, 0)
		case driver.ItemAlert:
			id := r.u32()
			_, _ = r.str(), r.str()
			actions := int(r.u32())
			for range actions {
				_ = r.str()
				_ = r.byte()
			}
			_ = r.byte() // sheet
			flags := r.byte()
			if flags&2 != 0 {
				_, _, _ = r.str(), r.str(), r.byte()
			}
			out.counts = append(out.counts, id)
		case driver.ItemOpenURL:
			c := r.u32()
			_ = r.str()
			out.counts = append(out.counts, c)
		case driver.ItemPermission:
			c := r.u32()
			_ = r.byte()
			_ = r.str()
			out.counts = append(out.counts, c)
		case driver.ItemReadClipboard:
			c := r.u32()
			_ = r.byte()
			out.counts = append(out.counts, c)
		case driver.ItemKeepAwake:
			c := r.u32()
			_ = r.byte()
			out.counts = append(out.counts, c)
		case driver.ItemReleaseAwake:
			out.counts = append(out.counts, r.u32())
		case driver.ItemSaveFile:
			c := r.u32()
			_, _, _ = r.str(), r.str(), r.str()
			out.counts = append(out.counts, c)
		case driver.ItemOpenSurface:
			id := r.u32()
			for range 4 {
				_ = r.points()
			}
			_ = r.byte()
			out.counts = append(out.counts, id)
		case driver.ItemOverflow:
			for range 4 {
				_ = r.points()
			}
			out.counts = append(out.counts, 0)
		case driver.ItemEvents:
			_ = r.u64()
			out.counts = append(out.counts, 0)
		default:
			// Remaining view-only items only appear in full remount tests where we
			// inspect the trailing ackSeq directly.
			if len(r.buf) >= 8 {
				out.ackSeq = binary.BigEndian.Uint64(r.buf[len(r.buf)-8:])
			}
			return out
		}
	}
	if len(r.buf) >= 8 {
		_ = r.u64() // geometry version
	}
	if len(r.buf) >= 4 {
		n := int(r.u32())
		for range n {
			_ = r.u32()
			spans := int(r.u32())
			for range spans {
				_, _, _ = r.u32(), r.u32(), r.byte()
				_ = r.str()
			}
		}
	}
	if len(r.buf) >= 4 {
		n := int(r.u32())
		for range n {
			_ = r.u32()
			flags := r.byte()
			if flags&1 != 0 {
				for range 20 {
					_ = r.float()
				}
			}
			_ = r.points()
		}
	}
	if len(r.buf) >= 8 {
		out.ackSeq = r.u64()
	}
	return out
}

func readPipeBatches(t *testing.T, pipe *os.File) []decodedTestBatch {
	t.Helper()
	if _, err := pipe.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	var out []decodedTestBatch
	wire := bufio.NewReader(pipe)
	for {
		kind, payload, err := readMessage(wire)
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		if kind == msgBatch {
			out = append(out, decodeTestBatch(t, payload))
		}
	}
}

// TestMixedBatchReplaysUnappliedOneTimeItemsOnRecreate reproduces #7788:
// a mixed batch carrying view changes and one-time nodeless items (alert,
// permission request, open URL) is dropped across Activity recreation before
// Java sends msgBatchApplied. Go replays those one-time items in the remount
// batch (and again across back-to-back recreations) until msgBatchApplied
// confirms the UI thread mounted them, after which later recreations restore
// only the view tree without duplicating the one-time items.
func TestMixedBatchReplaysUnappliedOneTimeItemsOnRecreate(t *testing.T) {
	rt := newFakeJavaTextRuntime()
	batches := make(chan decodedTestBatch, 16)
	var s *surface
	s = newSurface(nil, folderTestPipe{write: func(p []byte) (int, error) {
		if len(p) > 5 && p[0] == msgBatch {
			batches <- decodeTestBatch(t, p[5:])
		}
		return len(p), rt.handleFrame(s, p)
	}})
	env := driver.Environment{OS: driver.OSAndroid, PixelRatio: 2}
	s.env = env
	s.extendedMessages.Store(true)
	s.protocolFeatures.Store(featBatchAck)
	s.textRPC = newTextRPC(func(payload []byte, deadline time.Time) error {
		return s.sendRawBefore(msgTextRequest, deadline, payload)
	})
	defer s.textRPC.close()

	var scope *core.Scope
	var shown *core.Signal[bool]
	eng := engine.Start(s, func(cx *core.Scope) core.Node {
		scope = cx
		shown = core.NewSignal(cx, false)
		return core.View{Children: []core.Node{
			core.Show{
				When: func() bool { return shown.Get() },
				Then: func(*core.Scope) core.Node { return core.View{} },
			},
		}}
	}, engine.Options{Size: driver.Size{Width: 360, Height: 640}, Environment: env})
	s.engine = eng
	t.Cleanup(eng.Close)
	if err := eng.WaitApplied(t.Context(), 0); err != nil {
		t.Fatal(err)
	}
	// Drain the initial mount batch.
	for len(batches) > 0 {
		<-batches
	}

	// Commit a mixed batch: view change + alert + permission + open URL.
	scope.Post(func() {
		shown.Set(true)
		scope.ShowAlert(core.AlertConfig{Title: "Confirm", Actions: []core.AlertAction{{Label: "OK"}}}, func(int) {})
		scope.RequestPermission(core.PermissionCamera, func(core.PermissionStatus) {})
		scope.OpenURL("https://example.com", func(bool) {})
	})
	if err := eng.SyncContext(t.Context()); err != nil {
		t.Fatal(err)
	}

	var first decodedTestBatch
	select {
	case first = <-batches:
	case <-time.After(5 * time.Second):
		t.Fatal("mixed batch never reached pipe")
	}
	if first.root == 0 {
		t.Fatalf("expected mixed batch with nonzero root, got root 0")
	}
	if first.ackSeq == 0 {
		t.Fatal("mixed batch with one-time items had ackSeq = 0")
	}
	wantOneTime := []driver.ItemKind{driver.ItemAlert, driver.ItemPermission, driver.ItemOpenURL}
	hasAll := func(b decodedTestBatch) bool {
		idx := 0
		for _, k := range b.kinds {
			if idx < len(wantOneTime) && k == wantOneTime[idx] {
				idx++
			}
		}
		return idx == len(wantOneTime)
	}
	if !hasAll(first) {
		t.Fatalf("first mixed batch kinds = %v, missing %v", first.kinds, wantOneTime)
	}

	recreate := func(detachGen, attachGen uint64) decodedTestBatch {
		t.Helper()
		var dw writer
		dw.u32(0)
		dw.byte(surfaceDetach)
		dw.u64(detachGen)
		s.surfaceReport(&reader{buf: dw.buf})

		var aw writer
		aw.u32(0)
		aw.byte(surfaceResync)
		aw.u64(attachGen)
		s.surfaceReport(&reader{buf: aw.buf})

		if err := eng.SyncContext(t.Context()); err != nil {
			t.Fatal(err)
		}
		select {
		case b := <-batches:
			return b
		case <-time.After(5 * time.Second):
			t.Fatal("remount batch never arrived")
			return decodedTestBatch{}
		}
	}

	// Recreation 1 without BATCH_APPLIED: full view tree + replayed one-time items.
	remount1 := recreate(2, 3)
	if remount1.root == 0 || !slices.Contains(remount1.kinds, driver.ItemCreate) {
		t.Fatalf("remount1 did not restore view tree: root=%d kinds=%v", remount1.root, remount1.kinds)
	}
	if !hasAll(remount1) {
		t.Fatalf("remount1 lost one-time items: kinds=%v, want %v", remount1.kinds, wantOneTime)
	}
	if remount1.ackSeq <= first.ackSeq {
		t.Fatalf("remount1 ackSeq = %d, want > %d", remount1.ackSeq, first.ackSeq)
	}

	// Recreation 2 (back-to-back) before remount1 is applied: still replays.
	remount2 := recreate(4, 5)
	if !hasAll(remount2) {
		t.Fatalf("remount2 lost one-time items on second recreation: kinds=%v", remount2.kinds)
	}
	if remount2.ackSeq <= remount1.ackSeq {
		t.Fatalf("remount2 ackSeq = %d, want > %d", remount2.ackSeq, remount1.ackSeq)
	}

	// Java applies remount2 and sends BATCH_APPLIED(0, remount2.ackSeq).
	s.batchApplied(0, remount2.ackSeq)

	// Recreation 3 after BATCH_APPLIED: restores view tree only, no duplicated one-time items.
	remount3 := recreate(6, 7)
	if remount3.root == 0 || !slices.Contains(remount3.kinds, driver.ItemCreate) {
		t.Fatalf("remount3 did not restore view tree: root=%d kinds=%v", remount3.root, remount3.kinds)
	}
	for _, k := range wantOneTime {
		if slices.Contains(remount3.kinds, k) {
			t.Fatalf("remount3 duplicated already-applied item %v: kinds=%v", k, remount3.kinds)
		}
	}
	if remount3.ackSeq != 0 {
		t.Fatalf("remount3 without replayable items carried ackSeq = %d, want 0", remount3.ackSeq)
	}
}

// TestBatchAckSkipsViewOnlyDetachedAndLegacyBatches checks that view-only
// batches, detached control batches (root 0), legacy runtimes without
// featBatchAck, ItemOpenSurface (owned by reopenOverlays), and empty-path
// async-staged ItemSaveFile placeholders do not carry ack sequences or retain
// replay state.
func TestBatchAckSkipsViewOnlyDetachedAndLegacyBatches(t *testing.T) {
	openURL := driver.MountItem{Kind: driver.ItemOpenURL, Count: 9, Value: "https://example.com"}

	t.Run("view_only_has_no_ack", func(t *testing.T) {
		pipe, err := os.Create(filepath.Join(t.TempDir(), "pipe"))
		if err != nil {
			t.Fatal(err)
		}
		defer pipe.Close()
		s := surface{out: pipe, main: treeView{defaultsSent: true}}
		s.protocolFeatures.Store(featBatchAck)
		if err := s.mount(&s.main, &driver.MountBatch{
			Root:  1,
			Items: []driver.MountItem{{Kind: driver.ItemCreate, ID: 1, View: driver.KindView}},
		}); err != nil {
			t.Fatal(err)
		}
		got := readPipeBatches(t, pipe)
		if len(got) != 1 || got[0].ackSeq != 0 || len(s.main.unapplied) != 0 {
			t.Fatalf("view-only batch = %+v, unapplied=%d; want ackSeq=0 and 0 unapplied", got, len(s.main.unapplied))
		}
	})

	t.Run("detached_control_batch_has_no_ack", func(t *testing.T) {
		pipe, err := os.Create(filepath.Join(t.TempDir(), "pipe"))
		if err != nil {
			t.Fatal(err)
		}
		defer pipe.Close()
		s := surface{out: pipe, main: treeView{defaultsSent: true}}
		s.main.detached.Store(true)
		s.protocolFeatures.Store(featBatchAck)
		if err := s.mount(&s.main, &driver.MountBatch{
			Root:  1,
			Items: []driver.MountItem{{Kind: driver.ItemCreate, ID: 1, View: driver.KindView}, openURL},
		}); err != nil {
			t.Fatal(err)
		}
		got := readPipeBatches(t, pipe)
		if len(got) != 1 || got[0].root != 0 || got[0].ackSeq != 0 || len(s.main.unapplied) != 0 {
			t.Fatalf("detached batch = %+v, unapplied=%d; want root=0 ackSeq=0 unapplied=0", got, len(s.main.unapplied))
		}
	})

	t.Run("legacy_runtime_without_feature_has_no_ack", func(t *testing.T) {
		pipe, err := os.Create(filepath.Join(t.TempDir(), "pipe"))
		if err != nil {
			t.Fatal(err)
		}
		defer pipe.Close()
		s := surface{out: pipe, main: treeView{defaultsSent: true}}
		if err := s.mount(&s.main, &driver.MountBatch{
			Root:  1,
			Items: []driver.MountItem{{Kind: driver.ItemCreate, ID: 1, View: driver.KindView}, openURL},
		}); err != nil {
			t.Fatal(err)
		}
		got := readPipeBatches(t, pipe)
		if len(got) != 1 || got[0].ackSeq != 0 || len(s.main.unapplied) != 0 {
			t.Fatalf("legacy batch = %+v, unapplied=%d; want ackSeq=0 unapplied=0", got, len(s.main.unapplied))
		}
	})

	t.Run("open_surface_and_async_save_not_tracked", func(t *testing.T) {
		t.Setenv("NSGO_CACHE_DIR", t.TempDir())
		pipe, err := os.Create(filepath.Join(t.TempDir(), "pipe"))
		if err != nil {
			t.Fatal(err)
		}
		defer pipe.Close()
		s := surface{out: pipe, started: make(chan struct{}), main: treeView{defaultsSent: true}}
		s.protocolFeatures.Store(featBatchAck)
		release := make(chan struct{})
		t.Cleanup(func() {
			close(release)
			close(s.started)
		})
		if err := s.mount(&s.main, &driver.MountBatch{
			Root: 1,
			Items: []driver.MountItem{
				{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
				{Kind: driver.ItemOpenSurface, Payload: &driver.SurfaceConfig{ID: 2, Kind: driver.SurfaceOverlay}},
				{Kind: driver.ItemSaveFile, Count: 5, Payload: &driver.SaveRequest{
					Name:   "doc.txt",
					Opener: func() (io.ReadCloser, error) { <-release; return nil, io.EOF },
				}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		got := readPipeBatches(t, pipe)
		if len(got) != 1 || got[0].ackSeq != 0 || len(s.main.unapplied) != 0 {
			t.Fatalf("non-replayable batch = %+v, unapplied=%d; want ackSeq=0 unapplied=0", got, len(s.main.unapplied))
		}
	})

	t.Run("staged_save_file_is_tracked_and_replayed", func(t *testing.T) {
		pipe, err := os.Create(filepath.Join(t.TempDir(), "pipe"))
		if err != nil {
			t.Fatal(err)
		}
		defer pipe.Close()
		s := surface{out: pipe, main: treeView{defaultsSent: true}}
		s.protocolFeatures.Store(featBatchAck)
		if err := s.mount(&s.main, &driver.MountBatch{
			Root: 1,
			Items: []driver.MountItem{
				{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
				{Kind: driver.ItemSaveFile, Count: 7, Payload: &driver.SaveRequest{Path: "/staged/report.pdf", Name: "report.pdf", MIME: "application/pdf"}},
			},
		}); err != nil {
			t.Fatal(err)
		}
		got := readPipeBatches(t, pipe)
		if len(got) != 1 || got[0].ackSeq == 0 || len(s.main.unapplied) != 1 {
			t.Fatalf("staged save batch = %+v, unapplied=%d; want ackSeq>0 unapplied=1", got, len(s.main.unapplied))
		}
	})
}

// TestBatchAckPreservesOrderAndSecondarySurface verifies that replayed items
// precede newer one-time items in the remount batch, that secondary client
// surfaces replay on reattach and clear on forget, and that Go-opened overlays
// do not accumulate unapplied ack state.
func TestBatchAckPreservesOrderAndSecondarySurface(t *testing.T) {
	pipe, err := os.Create(filepath.Join(t.TempDir(), "pipe"))
	if err != nil {
		t.Fatal(err)
	}
	defer pipe.Close()

	clientID := surfaceClientBase + 1
	overlayID := uint32(2)
	s := surface{
		out:   pipe,
		fence: newSurfaceFence(),
		overlays: map[uint32]*overlay{
			clientID:  {clientScene: true, view: treeView{id: clientID, defaultsSent: true}},
			overlayID: {view: treeView{id: overlayID, defaultsSent: true}},
		},
	}
	s.extendedMessages.Store(true)
	s.protocolFeatures.Store(featBatchAck)

	// Go-opened overlay does not track ack state.
	if err := s.mount(&s.overlays[overlayID].view, &driver.MountBatch{
		Root:  1,
		Items: []driver.MountItem{{Kind: driver.ItemCreate, ID: 1, View: driver.KindView}, {Kind: driver.ItemOpenURL, Count: 1, Value: "https://overlay.example"}},
	}); err != nil {
		t.Fatal(err)
	}
	if len(s.overlays[overlayID].view.unapplied) != 0 {
		t.Fatalf("Go-opened overlay retained %d unapplied batches, want 0", len(s.overlays[overlayID].view.unapplied))
	}

	// Client surface sends mixed batch with OpenURL #1, dropped before ack.
	cv := &s.overlays[clientID].view
	if err := s.mount(cv, &driver.MountBatch{
		Root: 1,
		Items: []driver.MountItem{
			{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
			{Kind: driver.ItemOpenURL, Count: 1, Value: "https://first.example"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	s.resetTreeView(cv, clientID, 2)

	// Remount batch also carries a newer OpenURL #2: #1 must replay ahead of #2, after view creates.
	if err := s.mount(cv, &driver.MountBatch{
		Root: 1,
		Items: []driver.MountItem{
			{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
			{Kind: driver.ItemOpenURL, Count: 2, Value: "https://second.example"},
		},
	}); err != nil {
		t.Fatal(err)
	}

	got := readPipeBatches(t, pipe)
	remount := got[len(got)-1]
	wantKinds := []driver.ItemKind{driver.ItemCreate, driver.ItemOpenURL, driver.ItemOpenURL}
	wantCounts := []uint32{0, 1, 2}
	if !slices.Equal(remount.kinds, wantKinds) || !slices.Equal(remount.counts, wantCounts) {
		t.Fatalf("client remount kinds=%v counts=%v, want kinds=%v counts=%v", remount.kinds, remount.counts, wantKinds, wantCounts)
	}
	if remount.ackSeq == 0 {
		t.Fatal("client remount missing ackSeq")
	}

	// Ack clears unapplied; forget clears any residual replay state.
	s.batchApplied(clientID, remount.ackSeq)
	if len(cv.unapplied) != 0 {
		t.Fatalf("client surface still has %d unapplied batches after ack", len(cv.unapplied))
	}
	cv.pendingReplay = []driver.MountItem{{Kind: driver.ItemOpenURL, Count: 3, Value: "https://third.example"}}
	s.forget(s.overlays[clientID])
	if len(cv.unapplied) != 0 || len(cv.pendingReplay) != 0 {
		t.Fatalf("forget left unapplied=%d pendingReplay=%d", len(cv.unapplied), len(cv.pendingReplay))
	}
}

// TestBatchAckCoexistsWithProcessRequests verifies that when both
// featProcessRequests and featBatchAck are negotiated, service items extracted
// to extServiceItem are not tracked or replayed in mount batches while
// in-batch one-time requests (ItemAlert, ItemReadClipboard) still replay once
// across Activity recreation.
func TestBatchAckCoexistsWithProcessRequests(t *testing.T) {
	pipe, err := os.Create(filepath.Join(t.TempDir(), "pipe"))
	if err != nil {
		t.Fatal(err)
	}
	defer pipe.Close()

	s := surface{out: pipe, main: treeView{defaultsSent: true}}
	s.extendedMessages.Store(true)
	s.protocolFeatures.Store(featProcessRequests | featBatchAck)

	if err := s.mount(&s.main, &driver.MountBatch{
		Root: 1,
		Items: []driver.MountItem{
			{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
			{Kind: driver.ItemOpenURL, Count: 1, Value: "https://service.example"},
			{Kind: driver.ItemAlert, Payload: &driver.AlertConfig{ID: 10, Title: "Confirm", Actions: []driver.AlertAction{{Label: "OK"}}}},
			{Kind: driver.ItemReadClipboard, Count: 11, Clipboard: driver.ClipboardReadText},
		},
	}); err != nil {
		t.Fatal(err)
	}

	s.resetTreeView(&s.main, 0, 2)
	if err := s.mount(&s.main, &driver.MountBatch{
		Root:  1,
		Items: []driver.MountItem{{Kind: driver.ItemCreate, ID: 1, View: driver.KindView}},
	}); err != nil {
		t.Fatal(err)
	}

	got := readPipeBatches(t, pipe)
	if len(got) != 2 {
		t.Fatalf("got %d batches, want 2", len(got))
	}
	remount := got[1]
	wantKinds := []driver.ItemKind{driver.ItemCreate, driver.ItemAlert, driver.ItemReadClipboard}
	wantCounts := []uint32{0, 10, 11}
	if !slices.Equal(remount.kinds, wantKinds) || !slices.Equal(remount.counts, wantCounts) {
		t.Fatalf("remount kinds=%v counts=%v, want kinds=%v counts=%v", remount.kinds, remount.counts, wantKinds, wantCounts)
	}
	if remount.ackSeq <= got[0].ackSeq {
		t.Fatalf("remount ackSeq = %d, want > %d", remount.ackSeq, got[0].ackSeq)
	}
}
