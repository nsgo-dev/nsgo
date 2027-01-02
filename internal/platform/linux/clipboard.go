//go:build linux && !android

package linux

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	clipboardReadChunk  = 64 << 10
	maxClipboardTargets = 256
)

var (
	gCancellableNew    func() uintptr
	gCancellableCancel func(uintptr)
	cbClipboardChanged uintptr

	errClipboardChanged = errors.New("the clipboard changed while it was being read")
)

func bindClipboard() {
	purego.RegisterLibFunc(&gCancellableNew, gioLib, "g_cancellable_new")
	purego.RegisterLibFunc(&gCancellableCancel, gioLib, "g_cancellable_cancel")
	cbClipboardChanged = newCallback(clipboardChangedCallback)
}

// clipboardTrack follows GdkClipboard::changed on the GTK main thread so
// ClipboardChangeCount advances on local and remote ownership changes and
// in-flight snapshots abort as soon as the clipboard changes.
var clipboardTrack struct {
	clip      uintptr
	handlerID uint64
	count     int64
	readers   map[*clipboardSnapshot]struct{}
}

func ensureClipboardWatcher(clip uintptr) {
	if clip == 0 || gSignalConnectData == nil || cbClipboardChanged == 0 {
		return
	}
	if clipboardTrack.clip == clip && clipboardTrack.handlerID != 0 {
		return
	}
	if clipboardTrack.clip != 0 && clipboardTrack.handlerID != 0 && gSignalHandlerDisconnect != nil {
		gSignalHandlerDisconnect(clipboardTrack.clip, clipboardTrack.handlerID)
	}
	clipboardTrack.clip = clip
	clipboardTrack.handlerID = gSignalConnect(clip, "changed", cbClipboardChanged, 0)
	if clipboardTrack.count <= 0 {
		clipboardTrack.count = 1
	}
}

func clipboardChangedCallback(clip, _ uintptr) {
	if clip == 0 || clipboardTrack.clip != clip {
		return
	}
	clipboardTrack.count++
	if len(clipboardTrack.readers) == 0 {
		return
	}
	active := make([]*clipboardSnapshot, 0, len(clipboardTrack.readers))
	for s := range clipboardTrack.readers {
		if s.clip == clip {
			active = append(active, s)
		}
	}
	for _, s := range active {
		s.abortChanged()
	}
}

func clipboardChangeCount(clip uintptr) int64 {
	if clip == 0 {
		return -1
	}
	ensureClipboardWatcher(clip)
	return clipboardTrack.count
}

func clipboardFormats(clip uintptr) []string {
	if clip == 0 || gdkClipboardGetFormats == nil || gdkContentFormatsGetMimeTypes == nil {
		return nil
	}
	formats := gdkClipboardGetFormats(clip)
	if formats == 0 {
		return nil
	}
	var n uintptr
	mimes := gdkContentFormatsGetMimeTypes(formats, &n)
	if mimes == 0 {
		return nil
	}
	var raw []string
	for i := uintptr(0); ; i++ {
		ptr := *(*uintptr)(cPointer(mimes + i*unsafe.Sizeof(uintptr(0))))
		if ptr == 0 {
			break
		}
		raw = append(raw, goString(ptr))
		if len(raw) >= maxClipboardTargets*4 {
			break
		}
	}
	return filterClipboardMIMEs(raw)
}

func filterClipboardMIMEs(raw []string) []string {
	if len(raw) == 0 {
		return nil
	}
	out := make([]string, 0, min(len(raw), maxClipboardTargets))
	seen := make(map[string]bool, min(len(raw), maxClipboardTargets))
	for _, mime := range raw {
		if mime == "" || seen[mime] {
			continue
		}
		seen[mime] = true
		out = append(out, mime)
		if len(out) >= maxClipboardTargets {
			break
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// expandLinuxClipboardReps validates items, rejects duplicate explicit MIME
// names across items, and adds text/plain;charset=utf-8 ahead of text/plain
// when not explicitly supplied so plain-text readers receive UTF-8 text.
func expandLinuxClipboardReps(items []driver.ClipboardItem) ([]driver.ClipboardRepresentation, error) {
	if err := driver.ValidateClipboardItems(items); err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, nil
	}
	explicit := make(map[string]bool)
	total := 0
	for _, item := range items {
		total += len(item.Representations)
		for _, rep := range item.Representations {
			if explicit[rep.Type] {
				return nil, fmt.Errorf("Linux clipboard items repeat format %q", rep.Type)
			}
			explicit[rep.Type] = true
		}
	}
	added := make(map[string]bool, total+1)
	out := make([]driver.ClipboardRepresentation, 0, total+1)
	for _, item := range items {
		for _, rep := range item.Representations {
			if rep.Type == "text/plain" && !explicit["text/plain;charset=utf-8"] && !added["text/plain;charset=utf-8"] {
				added["text/plain;charset=utf-8"] = true
				out = append(out, driver.ClipboardRepresentation{Type: "text/plain;charset=utf-8", Data: rep.Data})
			}
			if added[rep.Type] {
				continue
			}
			added[rep.Type] = true
			out = append(out, rep)
		}
	}
	return out, nil
}

func setClipboardReps(clip uintptr, reps []driver.ClipboardRepresentation) error {
	if clip == 0 {
		return errors.New("GDK has no clipboard")
	}
	ensureClipboardWatcher(clip)
	if len(reps) == 0 {
		gdkClipboardSetContent(clip, 0)
		return nil
	}
	providers := make([]uintptr, 0, len(reps))
	defer func() {
		for _, p := range providers {
			if p != 0 && gObjectUnref != nil {
				gObjectUnref(p)
			}
		}
	}()
	for _, rep := range reps {
		var ptr unsafe.Pointer
		if len(rep.Data) > 0 {
			ptr = unsafe.Pointer(&rep.Data[0])
		}
		b := gBytesNew(ptr, uintptr(len(rep.Data)))
		if b == 0 {
			return fmt.Errorf("allocate clipboard format %q", rep.Type)
		}
		p := gdkContentProviderNewForBytes(cstr(rep.Type), b)
		gBytesUnref(b)
		if p == 0 {
			return fmt.Errorf("prepare clipboard format %q", rep.Type)
		}
		providers = append(providers, p)
	}
	var content uintptr
	if len(providers) == 1 {
		content = providers[0]
	} else {
		// gdk_content_provider_new_union takes ownership of each provider element.
		content = gdkContentProviderNewUnion(&providers[0], uintptr(len(providers)))
		runtime.KeepAlive(providers)
	}
	providers = nil
	if content == 0 {
		return errors.New("GDK could not build clipboard content")
	}
	ok := gdkClipboardSetContent(clip, content) != 0
	gObjectUnref(content)
	if !ok {
		return errors.New("GDK refused the clipboard items")
	}
	return nil
}

func (w *window) writeClipboardItems(items []driver.ClipboardItem) error {
	reps, err := expandLinuxClipboardReps(items)
	if err != nil {
		return err
	}
	clip := displayClipboard()
	if clip == 0 {
		return errors.New("GDK has no clipboard")
	}
	forgetClipboardWrite()
	return setClipboardReps(clip, reps)
}

type clipboardSnapshot struct {
	w           *window
	clip        uintptr
	clipRef     bool
	generation  int64
	mimes       []string
	index       int
	reps        []driver.ClipboardRepresentation
	totalBytes  int
	quota       int
	cancellable uintptr
	done        bool
	onDone      func([]driver.ClipboardItem, error)
}

func (w *window) readClipboardItems(clip uintptr, count uint32) {
	answer := func(items []driver.ClipboardItem, err error) {
		if w != nil && !w.closing.Load() {
			w.engine.Dispatch(driver.Event{
				Kind:  driver.EventClipboard,
				Count: count,
				Data:  driver.ClipboardResult{Items: items, Err: err},
			})
		}
	}
	if clip == 0 {
		answer(nil, nil)
		return
	}
	ensureClipboardWatcher(clip)
	mimes := clipboardFormats(clip)
	if len(mimes) == 0 {
		answer(nil, nil)
		return
	}
	snap := &clipboardSnapshot{
		w:          w,
		clip:       clip,
		generation: clipboardTrack.count,
		mimes:      mimes,
		quota:      driver.MaxClipboardImage,
		onDone:     answer,
	}
	snap.start()
}

func (s *clipboardSnapshot) start() {
	if s.quota <= 0 {
		s.quota = driver.MaxClipboardImage
	}
	if clipboardTrack.readers == nil {
		clipboardTrack.readers = make(map[*clipboardSnapshot]struct{})
	}
	clipboardTrack.readers[s] = struct{}{}
	if gObjectRef != nil && s.clip != 0 {
		gObjectRef(s.clip)
		s.clipRef = true
	}
	if gCancellableNew != nil {
		s.cancellable = gCancellableNew()
	}
	s.readNext()
}

func (s *clipboardSnapshot) readNext() {
	if s.done {
		return
	}
	if s.w != nil && s.w.closing.Load() {
		s.closeQuiet()
		return
	}
	if clipboardTrack.clip == s.clip && clipboardTrack.count != s.generation {
		s.finish(nil, errClipboardChanged)
		return
	}
	if s.index >= len(s.mimes) {
		if len(s.reps) == 0 {
			s.finish(nil, nil)
		} else {
			s.finish([]driver.ClipboardItem{{Representations: s.reps}}, nil)
		}
		return
	}
	mime := s.mimes[s.index]
	s.index++
	mimes := stringArray([]string{mime})
	gdkClipboardReadAsync(s.clip, mimes.array(), 0, s.cancellable, cbAsync, async(func(source, result uintptr) {
		stream := gdkClipboardReadFinish(source, result, 0, 0)
		if s.done || (s.w != nil && s.w.closing.Load()) {
			if stream != 0 {
				closePasteStream(stream)
			}
			if !s.done {
				s.closeQuiet()
			}
			return
		}
		if clipboardTrack.clip == s.clip && clipboardTrack.count != s.generation {
			if stream != 0 {
				closePasteStream(stream)
			}
			s.finish(nil, errClipboardChanged)
			return
		}
		if stream == 0 {
			s.readNext()
			return
		}
		s.readChunk(mime, stream, nil)
	}))
	runtime.KeepAlive(mimes)
}

func (s *clipboardSnapshot) readChunk(mime string, stream uintptr, buf []byte) {
	rem := s.quota - s.totalBytes - len(buf)
	if rem < 0 {
		closePasteStream(stream)
		s.finish(nil, driver.ErrClipboardQuota)
		return
	}
	// Request up to rem+1 bytes so an exact-quota stream hits EOF cleanly while
	// a stream with even one extra byte triggers ErrClipboardQuota immediately.
	want := min(uintptr(clipboardReadChunk), uintptr(rem)+1)
	gInputStreamReadBytesAsync(stream, want, 0, s.cancellable, cbAsync, async(func(source, result uintptr) {
		b := gInputStreamReadBytesFinish(source, result, 0)
		if s.done || (s.w != nil && s.w.closing.Load()) {
			if b != 0 {
				gBytesUnref(b)
			}
			closePasteStream(stream)
			if !s.done {
				s.closeQuiet()
			}
			return
		}
		if clipboardTrack.clip == s.clip && clipboardTrack.count != s.generation {
			if b != 0 {
				gBytesUnref(b)
			}
			closePasteStream(stream)
			s.finish(nil, errClipboardChanged)
			return
		}
		if b == 0 {
			closePasteStream(stream)
			s.readNext()
			return
		}
		var n uintptr
		ptr := gBytesGetData(b, &n)
		if n == 0 {
			gBytesUnref(b)
			closePasteStream(stream)
			s.totalBytes += len(buf)
			s.reps = append(s.reps, driver.ClipboardRepresentation{Type: mime, Data: buf})
			s.readNext()
			return
		}
		rem := s.quota - s.totalBytes - len(buf)
		if n > uintptr(rem) {
			gBytesUnref(b)
			closePasteStream(stream)
			s.finish(nil, driver.ErrClipboardQuota)
			return
		}
		if ptr != 0 {
			buf = append(buf, unsafe.Slice((*byte)(cPointer(ptr)), n)...)
		}
		gBytesUnref(b)
		s.readChunk(mime, stream, buf)
	}))
}

func (s *clipboardSnapshot) cleanup() {
	delete(clipboardTrack.readers, s)
	if s.cancellable != 0 {
		if gObjectUnref != nil {
			gObjectUnref(s.cancellable)
		}
		s.cancellable = 0
	}
	if s.clipRef {
		if gObjectUnref != nil {
			gObjectUnref(s.clip)
		}
		s.clipRef = false
	}
}

func (s *clipboardSnapshot) abortChanged() {
	if s.done {
		return
	}
	if s.cancellable != 0 && gCancellableCancel != nil {
		gCancellableCancel(s.cancellable)
	}
	s.finish(nil, errClipboardChanged)
}

func (s *clipboardSnapshot) closeQuiet() {
	if s.done {
		return
	}
	s.done = true
	if s.cancellable != 0 && gCancellableCancel != nil {
		gCancellableCancel(s.cancellable)
	}
	s.cleanup()
}

func (s *clipboardSnapshot) finish(items []driver.ClipboardItem, err error) {
	if s.done {
		return
	}
	s.done = true
	s.cleanup()
	if s.onDone != nil {
		s.onDone(items, err)
	}
}

func (w *window) cancelClipboardSnapshots() {
	if len(clipboardTrack.readers) == 0 {
		return
	}
	var owned []*clipboardSnapshot
	for s := range clipboardTrack.readers {
		if s.w == w {
			owned = append(owned, s)
		}
	}
	for _, s := range owned {
		s.closeQuiet()
	}
}
