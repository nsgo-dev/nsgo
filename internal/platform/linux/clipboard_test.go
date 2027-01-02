//go:build linux && !android

package linux

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestExpandLinuxClipboardReps(t *testing.T) {
	if reps, err := expandLinuxClipboardReps(nil); err != nil || len(reps) != 0 {
		t.Fatalf("expand(nil) = %v, %v", reps, err)
	}

	bin := []byte{0x00, 0x01, 0xff, 0xfe, 0x80}
	items := []driver.ClipboardItem{{Representations: []driver.ClipboardRepresentation{
		{Type: "text/plain", Data: []byte("hello")},
		{Type: "text/html", Data: []byte("<b>hello</b>")},
		{Type: "application/x-bin", Data: bin},
		{Type: "application/x-marker"},
	}}}
	got, err := expandLinuxClipboardReps(items)
	if err != nil {
		t.Fatalf("expand: %v", err)
	}
	wantTypes := []string{"text/plain;charset=utf-8", "text/plain", "text/html", "application/x-bin", "application/x-marker"}
	if len(got) != len(wantTypes) {
		t.Fatalf("expanded %d reps (%v), want %d", len(got), got, len(wantTypes))
	}
	for i, wantType := range wantTypes {
		if got[i].Type != wantType {
			t.Errorf("rep[%d].Type = %q, want %q", i, got[i].Type, wantType)
		}
	}
	if string(got[0].Data) != "hello" || !bytes.Equal(got[3].Data, bin) || len(got[4].Data) != 0 {
		t.Errorf("expanded payloads mismatch: %#v", got)
	}

	// Explicit text/plain;charset=utf-8 keeps its own payload even when text/plain appears first.
	explicit := []driver.ClipboardItem{{Representations: []driver.ClipboardRepresentation{
		{Type: "text/plain", Data: []byte("plain")},
		{Type: "text/plain;charset=utf-8", Data: []byte("utf8")},
	}}}
	got, err = expandLinuxClipboardReps(explicit)
	if err != nil {
		t.Fatalf("expand explicit utf8: %v", err)
	}
	if len(got) != 2 || string(got[0].Data) != "plain" || string(got[1].Data) != "utf8" {
		t.Errorf("explicit utf8 = %#v", got)
	}

	// Multiple items with distinct formats combine in order.
	multi := []driver.ClipboardItem{
		{Representations: []driver.ClipboardRepresentation{{Type: "text/html", Data: []byte("<p>a</p>")}}},
		{Representations: []driver.ClipboardRepresentation{{Type: "image/png", Data: []byte{0x89, 'P', 'N', 'G'}}}},
	}
	got, err = expandLinuxClipboardReps(multi)
	if err != nil || len(got) != 2 || got[0].Type != "text/html" || got[1].Type != "image/png" {
		t.Errorf("multi-item = %#v, %v", got, err)
	}

	// Duplicate explicit format across items is rejected.
	dup := []driver.ClipboardItem{
		{Representations: []driver.ClipboardRepresentation{{Type: "text/html", Data: []byte("a")}}},
		{Representations: []driver.ClipboardRepresentation{{Type: "text/html", Data: []byte("b")}}},
	}
	if _, err := expandLinuxClipboardReps(dup); err == nil {
		t.Error("expected error for duplicate format across items")
	}

	// Quota exceeded is rejected with ErrClipboardQuota.
	over := []driver.ClipboardItem{{Representations: []driver.ClipboardRepresentation{
		{Type: "application/octet-stream", Data: make([]byte, driver.MaxClipboardImage+1)},
	}}}
	if _, err := expandLinuxClipboardReps(over); !errors.Is(err, driver.ErrClipboardQuota) {
		t.Errorf("oversize err = %v, want ErrClipboardQuota", err)
	}
}

func TestFilterClipboardMIMEs(t *testing.T) {
	if got := filterClipboardMIMEs(nil); got != nil {
		t.Errorf("filter(nil) = %v", got)
	}
	got := filterClipboardMIMEs([]string{"", "text/plain", "text/html", "text/plain", "", "image/png"})
	if !slices.Equal(got, []string{"text/plain", "text/html", "image/png"}) {
		t.Errorf("filter = %v", got)
	}

	many := make([]string, maxClipboardTargets+20)
	for i := range many {
		many[i] = fmt.Sprintf("application/x-t-%d", i)
	}
	capped := filterClipboardMIMEs(many)
	if len(capped) != maxClipboardTargets {
		t.Errorf("capped len = %d, want %d", len(capped), maxClipboardTargets)
	}
}

type fakeClipboardEnv struct {
	clip           uintptr
	nextID         uintptr
	nextCancelID   uintptr
	refs           map[uintptr]int
	cancelled      map[uintptr]bool
	closedStreams  map[uintptr]bool
	freedBytes     map[uintptr]bool
	bytesPayloads  map[uintptr][]byte
	readQueue      []fakeReadReq
	chunkQueue     []fakeChunkReq
	cStrings       [][]byte
	cPtrs          []uintptr
	formats        []string
	connectCalls   int
	disconnectCall int
}

type fakeReadReq struct {
	mime        string
	cancellable uintptr
	callbackID  uintptr
}

type fakeChunkReq struct {
	stream      uintptr
	want        uintptr
	cancellable uintptr
	callbackID  uintptr
}

func newFakeClipboardEnv(t *testing.T) *fakeClipboardEnv {
	t.Helper()
	savedTrack := clipboardTrack
	savedGetFormats := gdkClipboardGetFormats
	savedGetMIMEs := gdkContentFormatsGetMimeTypes
	savedReadAsync := gdkClipboardReadAsync
	savedReadFinish := gdkClipboardReadFinish
	savedStreamReadAsync := gInputStreamReadBytesAsync
	savedStreamReadFinish := gInputStreamReadBytesFinish
	savedStreamCloseAsync := gInputStreamCloseAsync
	savedBytesGetData := gBytesGetData
	savedBytesUnref := gBytesUnref
	savedObjRef := gObjectRef
	savedObjUnref := gObjectUnref
	savedCancelNew := gCancellableNew
	savedCancel := gCancellableCancel
	savedConnect := gSignalConnectData
	savedDisconnect := gSignalHandlerDisconnect
	savedCBChanged := cbClipboardChanged
	savedCBAsync := cbAsync

	t.Cleanup(func() {
		clipboardTrack = savedTrack
		gdkClipboardGetFormats = savedGetFormats
		gdkContentFormatsGetMimeTypes = savedGetMIMEs
		gdkClipboardReadAsync = savedReadAsync
		gdkClipboardReadFinish = savedReadFinish
		gInputStreamReadBytesAsync = savedStreamReadAsync
		gInputStreamReadBytesFinish = savedStreamReadFinish
		gInputStreamCloseAsync = savedStreamCloseAsync
		gBytesGetData = savedBytesGetData
		gBytesUnref = savedBytesUnref
		gObjectRef = savedObjRef
		gObjectUnref = savedObjUnref
		gCancellableNew = savedCancelNew
		gCancellableCancel = savedCancel
		gSignalConnectData = savedConnect
		gSignalHandlerDisconnect = savedDisconnect
		cbClipboardChanged = savedCBChanged
		cbAsync = savedCBAsync
	})

	clipboardTrack = struct {
		clip      uintptr
		handlerID uint64
		count     int64
		readers   map[*clipboardSnapshot]struct{}
	}{}

	env := &fakeClipboardEnv{
		clip:          0x100,
		nextID:        0x1000,
		nextCancelID:  0x5000,
		refs:          map[uintptr]int{},
		cancelled:     map[uintptr]bool{},
		closedStreams: map[uintptr]bool{},
		freedBytes:    map[uintptr]bool{},
		bytesPayloads: map[uintptr][]byte{},
	}

	cbClipboardChanged = 0xdead
	cbAsync = 0xbeef

	gSignalConnectData = func(obj uintptr, signal *byte, cb, data, destroy uintptr, flags uint32) uint64 {
		env.connectCalls++
		return uint64(env.connectCalls)
	}
	gSignalHandlerDisconnect = func(obj uintptr, id uint64) {
		env.disconnectCall++
	}
	gObjectRef = func(obj uintptr) uintptr {
		env.refs[obj]++
		return obj
	}
	gObjectUnref = func(obj uintptr) {
		env.refs[obj]--
	}
	gCancellableNew = func() uintptr {
		env.nextCancelID++
		id := env.nextCancelID
		env.refs[id] = 1
		return id
	}
	gCancellableCancel = func(c uintptr) {
		env.cancelled[c] = true
	}
	gdkClipboardGetFormats = func(clip uintptr) uintptr {
		if clip != env.clip || len(env.formats) == 0 {
			return 0
		}
		return 0x200
	}
	gdkContentFormatsGetMimeTypes = func(formats uintptr, n *uintptr) uintptr {
		if formats == 0 || len(env.formats) == 0 {
			if n != nil {
				*n = 0
			}
			return 0
		}
		env.cStrings = make([][]byte, len(env.formats))
		env.cPtrs = make([]uintptr, len(env.formats)+1)
		for i, m := range env.formats {
			b := append([]byte(m), 0)
			env.cStrings[i] = b
			env.cPtrs[i] = uintptr(unsafe.Pointer(&b[0]))
		}
		env.cPtrs[len(env.formats)] = 0
		if n != nil {
			*n = uintptr(len(env.formats))
		}
		return uintptr(unsafe.Pointer(&env.cPtrs[0]))
	}
	gdkClipboardReadAsync = func(clip, mimes uintptr, prio int32, cancellable, cb, data uintptr) {
		ptr := *(*uintptr)(cPointer(mimes))
		env.readQueue = append(env.readQueue, fakeReadReq{
			mime:        goString(ptr),
			cancellable: cancellable,
			callbackID:  data,
		})
	}
	gdkClipboardReadFinish = func(source, result, outMIME, gerr uintptr) uintptr {
		return result // test passes stream handle directly as result
	}
	gInputStreamReadBytesAsync = func(stream, count uintptr, prio int32, cancellable, cb, data uintptr) {
		env.chunkQueue = append(env.chunkQueue, fakeChunkReq{
			stream:      stream,
			want:        count,
			cancellable: cancellable,
			callbackID:  data,
		})
	}
	gInputStreamReadBytesFinish = func(source, result, gerr uintptr) uintptr {
		return result // test passes GBytes handle directly as result
	}
	gInputStreamCloseAsync = func(stream uintptr, prio int32, cancellable, cb, data uintptr) {
		env.closedStreams[stream] = true
	}
	gBytesGetData = func(b uintptr, n *uintptr) uintptr {
		data := env.bytesPayloads[b]
		if n != nil {
			*n = uintptr(len(data))
		}
		if len(data) == 0 {
			return 0
		}
		return uintptr(unsafe.Pointer(&data[0]))
	}
	gBytesUnref = func(b uintptr) {
		env.freedBytes[b] = true
	}
	return env
}

func (e *fakeClipboardEnv) newStream() uintptr {
	e.nextID++
	id := e.nextID
	e.refs[id] = 1
	return id
}

func (e *fakeClipboardEnv) newBytes(data []byte) uintptr {
	e.nextID++
	id := e.nextID
	e.bytesPayloads[id] = slices.Clone(data)
	return id
}

func (e *fakeClipboardEnv) popRead(t *testing.T) fakeReadReq {
	t.Helper()
	if len(e.readQueue) == 0 {
		t.Fatal("expected pending gdk_clipboard_read_async")
	}
	req := e.readQueue[0]
	e.readQueue = e.readQueue[1:]
	return req
}

func (e *fakeClipboardEnv) popChunk(t *testing.T) fakeChunkReq {
	t.Helper()
	if len(e.chunkQueue) == 0 {
		t.Fatal("expected pending g_input_stream_read_bytes_async")
	}
	req := e.chunkQueue[0]
	e.chunkQueue = e.chunkQueue[1:]
	return req
}

func TestClipboardSnapshotAsyncStreams(t *testing.T) {
	t.Run("multi-representation multi-chunk and presence-only", func(t *testing.T) {
		env := newFakeClipboardEnv(t)
		env.formats = []string{"text/plain;charset=utf-8", "application/octet-stream", "application/x-marker"}
		ensureClipboardWatcher(env.clip)
		if got := clipboardChangeCount(env.clip); got != 1 {
			t.Fatalf("initial change count = %d, want 1", got)
		}

		var gotItems []driver.ClipboardItem
		var gotErr error
		calls := 0
		snap := &clipboardSnapshot{
			clip:       env.clip,
			generation: clipboardTrack.count,
			mimes:      clipboardFormats(env.clip),
			quota:      1024,
			onDone: func(items []driver.ClipboardItem, err error) {
				calls++
				gotItems, gotErr = items, err
			},
		}
		snap.start()

		// Target 1: text/plain;charset=utf-8 in 1 chunk + EOF
		r1 := env.popRead(t)
		if r1.mime != "text/plain;charset=utf-8" {
			t.Fatalf("mime 1 = %q", r1.mime)
		}
		s1 := env.newStream()
		asyncCallback(env.clip, s1, r1.callbackID)
		c1 := env.popChunk(t)
		b1 := env.newBytes([]byte("hello"))
		asyncCallback(s1, b1, c1.callbackID)
		c1eof := env.popChunk(t)
		b1eof := env.newBytes(nil)
		asyncCallback(s1, b1eof, c1eof.callbackID)

		// Target 2: binary non-UTF-8 across 2 chunks + EOF
		r2 := env.popRead(t)
		if r2.mime != "application/octet-stream" {
			t.Fatalf("mime 2 = %q", r2.mime)
		}
		s2 := env.newStream()
		asyncCallback(env.clip, s2, r2.callbackID)
		c2a := env.popChunk(t)
		b2a := env.newBytes([]byte{0x00, 0xff})
		asyncCallback(s2, b2a, c2a.callbackID)
		c2b := env.popChunk(t)
		b2b := env.newBytes([]byte{0xfe, 0x01})
		asyncCallback(s2, b2b, c2b.callbackID)
		c2eof := env.popChunk(t)
		b2eof := env.newBytes(nil)
		asyncCallback(s2, b2eof, c2eof.callbackID)

		// Target 3: 0-byte presence-only marker
		r3 := env.popRead(t)
		if r3.mime != "application/x-marker" {
			t.Fatalf("mime 3 = %q", r3.mime)
		}
		s3 := env.newStream()
		asyncCallback(env.clip, s3, r3.callbackID)
		c3eof := env.popChunk(t)
		b3eof := env.newBytes(nil)
		asyncCallback(s3, b3eof, c3eof.callbackID)

		if calls != 1 || gotErr != nil || len(gotItems) != 1 {
			t.Fatalf("calls=%d err=%v items=%#v", calls, gotErr, gotItems)
		}
		reps := gotItems[0].Representations
		if len(reps) != 3 {
			t.Fatalf("reps = %#v", reps)
		}
		if reps[0].Type != "text/plain;charset=utf-8" || string(reps[0].Data) != "hello" {
			t.Errorf("rep[0] = %#v", reps[0])
		}
		if reps[1].Type != "application/octet-stream" || !bytes.Equal(reps[1].Data, []byte{0x00, 0xff, 0xfe, 0x01}) {
			t.Errorf("rep[1] = %#v", reps[1])
		}
		if reps[2].Type != "application/x-marker" || len(reps[2].Data) != 0 {
			t.Errorf("rep[2] = %#v", reps[2])
		}
		for _, s := range []uintptr{s1, s2, s3} {
			if !env.closedStreams[s] || env.refs[s] != 0 {
				t.Errorf("stream %#x closed=%v refs=%d", s, env.closedStreams[s], env.refs[s])
			}
		}
		for _, b := range []uintptr{b1, b1eof, b2a, b2b, b2eof, b3eof} {
			if !env.freedBytes[b] {
				t.Errorf("bytes %#x not unreffed", b)
			}
		}
		if env.refs[env.clip] != 0 || len(clipboardTrack.readers) != 0 {
			t.Errorf("leaked clip refs=%d readers=%d", env.refs[env.clip], len(clipboardTrack.readers))
		}
	})

	t.Run("skips unreadable and broken targets without losing quota", func(t *testing.T) {
		env := newFakeClipboardEnv(t)
		env.formats = []string{"bad/open", "text/plain", "bad/stream", "text/html"}
		ensureClipboardWatcher(env.clip)

		var gotItems []driver.ClipboardItem
		var gotErr error
		snap := &clipboardSnapshot{
			clip:       env.clip,
			generation: clipboardTrack.count,
			mimes:      clipboardFormats(env.clip),
			quota:      10,
			onDone:     func(items []driver.ClipboardItem, err error) { gotItems, gotErr = items, err },
		}
		snap.start()

		// Target 1: open fails (stream == 0)
		r1 := env.popRead(t)
		asyncCallback(env.clip, 0, r1.callbackID)

		// Target 2: 5 bytes
		r2 := env.popRead(t)
		s2 := env.newStream()
		asyncCallback(env.clip, s2, r2.callbackID)
		c2 := env.popChunk(t)
		asyncCallback(s2, env.newBytes([]byte("12345")), c2.callbackID)
		c2eof := env.popChunk(t)
		asyncCallback(s2, env.newBytes(nil), c2eof.callbackID)

		// Target 3: reads 4 bytes then fails mid-stream (b == 0); those 4 bytes must not consume quota
		r3 := env.popRead(t)
		s3 := env.newStream()
		asyncCallback(env.clip, s3, r3.callbackID)
		c3a := env.popChunk(t)
		asyncCallback(s3, env.newBytes([]byte("xxxx")), c3a.callbackID)
		c3err := env.popChunk(t)
		asyncCallback(s3, 0, c3err.callbackID)
		if !env.closedStreams[s3] || env.refs[s3] != 0 {
			t.Fatalf("broken stream not closed/unreffed")
		}

		// Target 4: 5 bytes (total committed = 10 == exact quota)
		r4 := env.popRead(t)
		s4 := env.newStream()
		asyncCallback(env.clip, s4, r4.callbackID)
		c4 := env.popChunk(t)
		asyncCallback(s4, env.newBytes([]byte("abcde")), c4.callbackID)
		c4eof := env.popChunk(t)
		if c4eof.want != 1 {
			t.Errorf("EOF probe at exact quota asked for %d bytes, want 1", c4eof.want)
		}
		asyncCallback(s4, env.newBytes(nil), c4eof.callbackID)

		if gotErr != nil || len(gotItems) != 1 || len(gotItems[0].Representations) != 2 {
			t.Fatalf("got items=%#v err=%v", gotItems, gotErr)
		}
		if gotItems[0].Representations[0].Type != "text/plain" || string(gotItems[0].Representations[0].Data) != "12345" ||
			gotItems[0].Representations[1].Type != "text/html" || string(gotItems[0].Representations[1].Data) != "abcde" {
			t.Errorf("reps = %#v", gotItems[0].Representations)
		}
	})

	t.Run("all targets unreadable yields empty result", func(t *testing.T) {
		env := newFakeClipboardEnv(t)
		env.formats = []string{"bad/one", "bad/two"}
		ensureClipboardWatcher(env.clip)

		var gotItems []driver.ClipboardItem
		var gotErr error
		called := false
		snap := &clipboardSnapshot{
			clip:       env.clip,
			generation: clipboardTrack.count,
			mimes:      clipboardFormats(env.clip),
			quota:      100,
			onDone:     func(items []driver.ClipboardItem, err error) { called = true; gotItems, gotErr = items, err },
		}
		snap.start()
		asyncCallback(env.clip, 0, env.popRead(t).callbackID)
		asyncCallback(env.clip, 0, env.popRead(t).callbackID)
		if !called || gotErr != nil || len(gotItems) != 0 {
			t.Fatalf("called=%v items=%#v err=%v", called, gotItems, gotErr)
		}
	})

	t.Run("quota exceeded aborts immediately and closes stream", func(t *testing.T) {
		env := newFakeClipboardEnv(t)
		env.formats = []string{"application/octet-stream", "text/plain"}
		ensureClipboardWatcher(env.clip)

		var gotErr error
		snap := &clipboardSnapshot{
			clip:       env.clip,
			generation: clipboardTrack.count,
			mimes:      clipboardFormats(env.clip),
			quota:      8,
			onDone:     func(_ []driver.ClipboardItem, err error) { gotErr = err },
		}
		snap.start()
		s1 := env.newStream()
		asyncCallback(env.clip, s1, env.popRead(t).callbackID)
		c1 := env.popChunk(t)
		if c1.want != 9 {
			t.Errorf("want = %d, expected quota+1 (9)", c1.want)
		}
		b := env.newBytes([]byte("123456789"))
		asyncCallback(s1, b, c1.callbackID)

		if !errors.Is(gotErr, driver.ErrClipboardQuota) {
			t.Fatalf("err = %v, want ErrClipboardQuota", gotErr)
		}
		if !env.freedBytes[b] || !env.closedStreams[s1] || env.refs[s1] != 0 {
			t.Errorf("resources not cleaned up on quota error")
		}
		if len(env.readQueue) != 0 {
			t.Errorf("should not start reading subsequent target after quota failure")
		}
	})

	t.Run("ownership change aborts during read_async and ignores late callback", func(t *testing.T) {
		env := newFakeClipboardEnv(t)
		env.formats = []string{"text/plain"}
		ensureClipboardWatcher(env.clip)
		before := clipboardChangeCount(env.clip)

		calls := 0
		var gotErr error
		snap := &clipboardSnapshot{
			clip:       env.clip,
			generation: clipboardTrack.count,
			mimes:      clipboardFormats(env.clip),
			quota:      1024,
			onDone:     func(_ []driver.ClipboardItem, err error) { calls++; gotErr = err },
		}
		snap.start()
		r1 := env.popRead(t)

		clipboardChangedCallback(env.clip, 0)
		if clipboardChangeCount(env.clip) != before+1 {
			t.Errorf("change count did not advance")
		}
		if !env.cancelled[r1.cancellable] {
			t.Error("GCancellable was not cancelled on ownership change")
		}
		if calls != 1 || !errors.Is(gotErr, errClipboardChanged) {
			t.Fatalf("calls=%d err=%v, want 1 and errClipboardChanged", calls, gotErr)
		}

		// Late callback returning a stream must close & unref it and not double-call onDone.
		lateStream := env.newStream()
		asyncCallback(env.clip, lateStream, r1.callbackID)
		if calls != 1 {
			t.Errorf("onDone called %d times after late callback", calls)
		}
		if !env.closedStreams[lateStream] || env.refs[lateStream] != 0 {
			t.Errorf("late stream was not closed/unreffed")
		}
	})

	t.Run("ownership change aborts during stream_read and cleans up late bytes", func(t *testing.T) {
		env := newFakeClipboardEnv(t)
		env.formats = []string{"text/plain"}
		ensureClipboardWatcher(env.clip)

		calls := 0
		var gotErr error
		snap := &clipboardSnapshot{
			clip:       env.clip,
			generation: clipboardTrack.count,
			mimes:      clipboardFormats(env.clip),
			quota:      1024,
			onDone:     func(_ []driver.ClipboardItem, err error) { calls++; gotErr = err },
		}
		snap.start()
		s1 := env.newStream()
		asyncCallback(env.clip, s1, env.popRead(t).callbackID)
		c1 := env.popChunk(t)

		clipboardChangedCallback(env.clip, 0)
		if !env.cancelled[c1.cancellable] || calls != 1 || !errors.Is(gotErr, errClipboardChanged) {
			t.Fatalf("cancelled=%v calls=%d err=%v", env.cancelled[c1.cancellable], calls, gotErr)
		}

		lateBytes := env.newBytes([]byte("late"))
		asyncCallback(s1, lateBytes, c1.callbackID)
		if calls != 1 || !env.freedBytes[lateBytes] || !env.closedStreams[s1] || env.refs[s1] != 0 {
			t.Errorf("late chunk cleanup failed: calls=%d freed=%v closed=%v refs=%d",
				calls, env.freedBytes[lateBytes], env.closedStreams[s1], env.refs[s1])
		}
	})

	t.Run("window close cancels snapshot quietly", func(t *testing.T) {
		env := newFakeClipboardEnv(t)
		env.formats = []string{"text/plain"}
		ensureClipboardWatcher(env.clip)

		w := &window{}
		calls := 0
		snap := &clipboardSnapshot{
			w:          w,
			clip:       env.clip,
			generation: clipboardTrack.count,
			mimes:      clipboardFormats(env.clip),
			quota:      1024,
			onDone:     func(_ []driver.ClipboardItem, _ error) { calls++ },
		}
		snap.start()
		r1 := env.popRead(t)

		w.closing.Store(true)
		w.cancelClipboardSnapshots()
		if !env.cancelled[r1.cancellable] || calls != 0 || len(clipboardTrack.readers) != 0 {
			t.Fatalf("cancelled=%v calls=%d readers=%d", env.cancelled[r1.cancellable], calls, len(clipboardTrack.readers))
		}
		lateStream := env.newStream()
		asyncCallback(env.clip, lateStream, r1.callbackID)
		if calls != 0 || !env.closedStreams[lateStream] || env.refs[lateStream] != 0 {
			t.Errorf("late callback after close leaked or dispatched")
		}
	})
}
