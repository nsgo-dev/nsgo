//go:build js && wasm

package web

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"strings"
	"sync"
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func init() { driver.BlobFile = blobFile }

// dropped holds the File each blob: URL a drop made stands for, by URL, as long as the page lives, as the URL does.
var dropped sync.Map

// droppedURL makes a blob: URL for a dropped File, its name as the fragment, and remembers the File for blobFile.
func droppedURL(f js.Value) string {
	u := js.Global().Get("URL").Call("createObjectURL", f).String()
	dropped.Store(u, f)
	return u + "#" + url.PathEscape(f.Get("name").String())
}

// blobFile is the file the blob: URL raw stands for: the File a drop made it for, read a slice at a time, or else what fetching raw answers.
func blobFile(raw, name string) driver.File {
	f := driver.File{Name: name, MIME: driver.MIMEForFile(name)}
	if v, ok := dropped.Load(raw); ok {
		blob := v.(js.Value)
		size := int64(blob.Get("size").Float())
		if t := blob.Get("type").String(); t != "" {
			f.MIME = t
		}
		f.Size, f.Modified = size, modified(blob)
		f.Opener = func() (io.ReadCloser, error) { return &blobReader{blob: blob, size: size}, nil }
		return f
	}
	f.Opener = func() (io.ReadCloser, error) {
		response, err := await(js.Global().Call("fetch", raw))
		if err != nil {
			return nil, err
		}
		if !response.Get("ok").Bool() {
			return nil, fmt.Errorf("web: reading %s: HTTP %d", raw, response.Get("status").Int())
		}
		blob, err := await(response.Call("blob"))
		if err != nil {
			return nil, err
		}
		return &blobReader{blob: blob, size: int64(blob.Get("size").Float())}, nil
	}
	return f
}

// pickFiles shows the browser's file chooser for the files r offers; a
// picked file has no path, so it reads from its blob. A cancelled
// chooser answers with none.
func (s *surface) pickFiles(r driver.FilesRequest, id uint32) {
	s.choose(func(input js.Value) {
		if len(r.Types) > 0 {
			input.Set("accept", strings.Join(r.Types, ","))
		}
		input.Set("multiple", driver.PicksSeveral(r.Limit))
	}, func(list js.Value) {
		var files []driver.File
		for i := range list.Length() {
			blob := list.Index(i)
			size := int64(blob.Get("size").Float())
			files = append(files, driver.File{Name: blob.Get("name").String(), MIME: blob.Get("type").String(), Size: size,
				Modified: modified(blob),
				Opener:   func() (io.ReadCloser, error) { return &blobReader{blob: blob, size: size}, nil }})
		}
		s.engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: id, Data: files})
	})
}

// choose shows an <input type=file> that set configures and calls done
// with the files chosen, an empty list when cancelled.
func (s *surface) choose(set func(input js.Value), done func(list js.Value)) {
	input := s.doc.Call("createElement", "input")
	input.Set("type", "file")
	set(input)
	var change, cancel js.Func
	answered := false
	answer := func(list js.Value) {
		if answered {
			return
		}
		answered = true
		change.Release()
		cancel.Release()
		done(list)
	}
	change = js.FuncOf(func(js.Value, []js.Value) any { answer(input.Get("files")); return nil })
	cancel = js.FuncOf(func(js.Value, []js.Value) any { answer(js.Global().Get("Array").New()); return nil })
	input.Call("addEventListener", "change", change)
	input.Call("addEventListener", "cancel", cancel)
	input.Call("click")
}

// pickDirectories shows the browser's folder picker, which picks one
// folder: showDirectoryPicker (in readwrite mode when r.Write is set), whose
// handle reads and writes the folder as the app opens it, or where the browser
// has none an <input webkitdirectory>, which lists the folder whole read-only
// and leaves out the folders holding no files. A cancelled picker answers with
// none.
func (s *surface) pickDirectories(r driver.DirectoriesRequest, id uint32) {
	pickDirectories(r, id, s.pickTree, s.engine.Dispatch)
}

func pickDirectories(r driver.DirectoriesRequest, id uint32, fallback func(func([]driver.Directory, error)), dispatch func(driver.Event)) {
	answer := func(dirs []driver.Directory, err error) {
		ev := driver.Event{Kind: driver.EventFiles, Count: id, Data: dirs}
		if err != nil {
			ev.Text = err.Error()
		}
		dispatch(ev)
	}
	picker := js.Global().Get("showDirectoryPicker")
	if picker.Type() != js.TypeFunction {
		if fallback != nil {
			fallback(answer)
		} else {
			answer(nil, errors.New(driver.NoDirectoryPicker))
		}
		return
	}
	finish := func(h js.Value, writable bool) {
		answer([]driver.Directory{{
			Name:     h.Get("name").String(),
			FS:       driver.FolderFS(handles{}, driver.FolderEntry{Handle: handleRef{handle: h}}),
			Writable: writable,
		}}, nil)
	}
	then(picker.Invoke(map[string]any{"mode": directoryPickerMode(r.Write)}), func(h js.Value) {
		if !r.Write {
			finish(h, false)
			return
		}
		if h.Get("queryPermission").Type() != js.TypeFunction {
			finish(h, true)
			return
		}
		then(h.Call("queryPermission", map[string]any{"mode": "readwrite"}), func(state js.Value) {
			finish(h, state.Type() == js.TypeString && state.String() == "granted")
		}, func(js.Value) {
			finish(h, false)
		})
	}, func(e js.Value) {
		if errorName(e) == "AbortError" {
			answer(nil, nil)
		} else {
			answer(nil, jsError(e))
		}
	})
}

// pickTree picks a folder with <input webkitdirectory>, whose files name
// their paths from the folder picked.
func (s *surface) pickTree(answer func([]driver.Directory, error)) {
	s.choose(func(input js.Value) { input.Set("webkitdirectory", true) }, func(list js.Value) {
		if list.Length() == 0 {
			answer(nil, nil)
			return
		}
		var name string
		files := make([]driver.TreeFile, list.Length())
		for i := range files {
			blob := list.Index(i)
			size := int64(blob.Get("size").Float())
			var rel string
			name, rel, _ = strings.Cut(blob.Get("webkitRelativePath").String(), "/")
			files[i] = driver.TreeFile{Path: rel, Size: size, Modified: modified(blob),
				Open: func() (io.ReadSeekCloser, error) { return &blobReader{blob: blob, size: size}, nil }}
		}
		answer([]driver.Directory{{Name: name, FS: driver.TreeFS(files)}}, nil)
	})
}

// handleRef holds a File System Access API handle alongside its parent
// FileSystemDirectoryHandle (zero for the picked root) so Remove and Rename
// can operate through the parent directory.
type handleRef struct {
	handle js.Value
	parent js.Value
}

// handles reads and writes a folder through its FileSystemDirectoryHandle,
// each entry's handleRef its FolderEntry's Handle.
type handles struct{}

var _ driver.FolderWriteSource = handles{}

func (handles) List(_ string, e driver.FolderEntry) ([]driver.FolderEntry, error) {
	ref, ok := e.Handle.(handleRef)
	if !ok || !ref.handle.Truthy() {
		return nil, fs.ErrInvalid
	}
	it := ref.handle.Call("values")
	var entries []driver.FolderEntry
	var files []any // the File of each file, in order
	for {
		next, err := awaitFS(it.Call("next"))
		if err != nil {
			return nil, err
		}
		if next.Get("done").Truthy() {
			break
		}
		h := next.Get("value")
		dir := h.Get("kind").String() == "directory"
		entries = append(entries, driver.FolderEntry{
			Name:   h.Get("name").String(),
			Dir:    dir,
			Handle: handleRef{handle: h, parent: ref.handle},
		})
		if !dir {
			files = append(files, h.Call("getFile"))
		}
	}
	if len(files) == 0 {
		return entries, nil
	}
	// The files' sizes and times, read together.
	all, err := awaitFS(js.Global().Get("Promise").Call("all", files))
	if err != nil {
		return nil, err
	}
	n := 0
	for i := range entries {
		if e := &entries[i]; !e.Dir {
			blob := all.Index(n)
			n++
			e.Size, e.Modified = int64(blob.Get("size").Float()), modified(blob)
		}
	}
	return entries, nil
}

func (handles) Open(_ string, e driver.FolderEntry) (io.ReadSeekCloser, error) {
	ref, ok := e.Handle.(handleRef)
	if !ok || !ref.handle.Truthy() {
		return nil, fs.ErrInvalid
	}
	blob, err := awaitFS(ref.handle.Call("getFile"))
	if err != nil {
		return nil, err
	}
	return &blobReader{blob: blob, size: int64(blob.Get("size").Float())}, nil
}

func (handles) Create(dir driver.FolderEntry, name string) (driver.FolderEntry, error) {
	if !validWebEntryName(name) {
		return driver.FolderEntry{}, fs.ErrInvalid
	}
	parent, ok := dir.Handle.(handleRef)
	if !ok || !parent.handle.Truthy() {
		return driver.FolderEntry{}, fs.ErrInvalid
	}
	h, err := awaitFS(parent.handle.Call("getFileHandle", name, map[string]any{"create": true}))
	if err != nil {
		return driver.FolderEntry{}, err
	}
	return driver.FolderEntry{
		Name:   h.Get("name").String(),
		Handle: handleRef{handle: h, parent: parent.handle},
	}, nil
}

func (handles) Mkdir(dir driver.FolderEntry, name string) (driver.FolderEntry, error) {
	if !validWebEntryName(name) {
		return driver.FolderEntry{}, fs.ErrInvalid
	}
	parent, ok := dir.Handle.(handleRef)
	if !ok || !parent.handle.Truthy() {
		return driver.FolderEntry{}, fs.ErrInvalid
	}
	h, err := awaitFS(parent.handle.Call("getDirectoryHandle", name, map[string]any{"create": true}))
	if err != nil {
		return driver.FolderEntry{}, err
	}
	return driver.FolderEntry{
		Name:   h.Get("name").String(),
		Dir:    true,
		Handle: handleRef{handle: h, parent: parent.handle},
	}, nil
}

func (handles) OpenWriter(e driver.FolderEntry) (io.WriteCloser, error) {
	ref, ok := e.Handle.(handleRef)
	if !ok || !ref.handle.Truthy() {
		return nil, fs.ErrInvalid
	}
	stream, err := awaitFS(ref.handle.Call("createWritable"))
	if err != nil {
		return nil, err
	}
	return &writableFileWriter{stream: stream}, nil
}

// Rename renames e in its parent directory. It uses native FileSystemHandle.move
// when the browser exposes it (Chromium FileSystemFileHandle.move), falling back
// to a safe copy-commit-remove sequence for files when move is absent or
// unsupported, and returning errors.ErrUnsupported for directories without move
// rather than performing a non-atomic recursive copy and recursive delete.
func (handles) Rename(e driver.FolderEntry, name string) (driver.FolderEntry, error) {
	if !validWebEntryName(name) {
		return driver.FolderEntry{}, fs.ErrInvalid
	}
	ref, ok := e.Handle.(handleRef)
	if !ok || !ref.handle.Truthy() || !ref.parent.Truthy() {
		return driver.FolderEntry{}, fs.ErrInvalid
	}
	if ref.handle.Get("move").Type() == js.TypeFunction {
		_, err := awaitFS(ref.handle.Call("move", name))
		if err == nil {
			e.Name = ref.handle.Get("name").String()
			return e, nil
		}
		if !errors.Is(err, errors.ErrUnsupported) {
			return driver.FolderEntry{}, err
		}
	}
	if e.Dir {
		return driver.FolderEntry{}, fmt.Errorf("web: renaming a directory: %w", errors.ErrUnsupported)
	}
	blob, err := awaitFS(ref.handle.Call("getFile"))
	if err != nil {
		return driver.FolderEntry{}, err
	}
	dst, err := awaitFS(ref.parent.Call("getFileHandle", name, map[string]any{"create": true}))
	if err != nil {
		return driver.FolderEntry{}, err
	}
	dstName := dst.Get("name").String()
	if dstName != name {
		_, _ = awaitFS(ref.parent.Call("removeEntry", dstName))
		return driver.FolderEntry{}, fmt.Errorf("the folder named it %q: %w", dstName, fs.ErrInvalid)
	}
	stream, err := awaitFS(dst.Call("createWritable"))
	if err != nil {
		_, _ = awaitFS(ref.parent.Call("removeEntry", dstName))
		return driver.FolderEntry{}, err
	}
	if _, err := awaitFS(stream.Call("write", blob)); err != nil {
		abortWritable(stream)
		_, _ = awaitFS(ref.parent.Call("removeEntry", dstName))
		return driver.FolderEntry{}, err
	}
	if _, err := awaitFS(stream.Call("close")); err != nil {
		abortWritable(stream)
		_, _ = awaitFS(ref.parent.Call("removeEntry", dstName))
		return driver.FolderEntry{}, err
	}
	if _, err := awaitFS(ref.parent.Call("removeEntry", e.Name)); err != nil {
		_, _ = awaitFS(ref.parent.Call("removeEntry", dstName))
		return driver.FolderEntry{}, err
	}
	return driver.FolderEntry{
		Name:     dstName,
		Size:     int64(blob.Get("size").Float()),
		Modified: modified(blob),
		Handle:   handleRef{handle: dst, parent: ref.parent},
	}, nil
}

func (handles) Remove(e driver.FolderEntry) error {
	if !validWebEntryName(e.Name) {
		return fs.ErrInvalid
	}
	ref, ok := e.Handle.(handleRef)
	if !ok || !ref.parent.Truthy() {
		return fs.ErrInvalid
	}
	_, err := awaitFS(ref.parent.Call("removeEntry", e.Name))
	return err
}

// folderWriteChunk bounds each Uint8Array passed to FileSystemWritableFileStream.write.
const folderWriteChunk = 256 << 10

// writableFileWriter streams bytes to a browser FileSystemWritableFileStream
// and commits on Close. A failed write aborts the stream so partial bytes are
// never committed and the file lock is released before returning.
type writableFileWriter struct {
	stream js.Value

	mu      sync.Mutex
	closed  bool
	aborted bool
}

func (w *writableFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed || w.aborted {
		return 0, fs.ErrClosed
	}
	var total int
	for len(p) > 0 {
		chunk := p[:min(len(p), folderWriteChunk)]
		buf := js.Global().Get("Uint8Array").New(len(chunk))
		js.CopyBytesToJS(buf, chunk)
		if _, err := awaitFS(w.stream.Call("write", buf)); err != nil {
			abortWritable(w.stream)
			w.aborted = true
			return total, err
		}
		total += len(chunk)
		p = p[len(chunk):]
	}
	return total, nil
}

func (w *writableFileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return nil
	}
	w.closed = true
	if w.aborted {
		return nil
	}
	if _, err := awaitFS(w.stream.Call("close")); err != nil {
		abortWritable(w.stream)
		w.aborted = true
		return err
	}
	return nil
}

func abortWritable(stream js.Value) {
	if stream.Truthy() && stream.Get("abort").Type() == js.TypeFunction {
		_, _ = awaitFS(stream.Call("abort"))
	}
}

// await waits for promise on a goroutine other than the one running
// JavaScript's callbacks, which would never see it settle.
func await(promise js.Value) (js.Value, error) {
	type result struct {
		v   js.Value
		err error
	}
	done := make(chan result, 1)
	then(promise, func(v js.Value) { done <- result{v: v} }, func(e js.Value) { done <- result{err: jsError(e)} })
	r := <-done
	return r.v, r.err
}

// awaitFS waits for a File System Access API promise, mapping DOMException
// names to standard Go fs/errors sentinels.
func awaitFS(promise js.Value) (js.Value, error) {
	type result struct {
		v   js.Value
		err error
	}
	done := make(chan result, 1)
	then(promise, func(v js.Value) { done <- result{v: v} }, func(e js.Value) { done <- result{err: fsJSError(e)} })
	r := <-done
	return r.v, r.err
}

func fsJSError(e js.Value) error {
	msg := ""
	if e.Type() == js.TypeObject && e.Get("message").Type() == js.TypeString {
		msg = e.Get("message").String()
	} else {
		msg = e.String()
	}
	return mapFSJSError(errorName(e), msg)
}

// modified is when a File last changed.
func modified(blob js.Value) time.Time {
	return time.UnixMilli(int64(blob.Get("lastModified").Float()))
}

// errorName is a rejection's DOMException name, "" for another reason.
func errorName(e js.Value) string {
	if e.Type() == js.TypeObject && e.Get("name").Type() == js.TypeString {
		return e.Get("name").String()
	}
	return ""
}

// blobReader reads a Blob a slice at a time, each a promise the reading
// goroutine waits for, so a large file never sits in memory whole; it
// seeks anywhere.
type blobReader struct {
	blob      js.Value
	off, size int64
}

func (b *blobReader) Read(p []byte) (int, error) {
	if b.off >= b.size {
		return 0, io.EOF
	}
	n := min(int64(len(p)), b.size-b.off, 1<<20)
	buf, err := await(b.blob.Call("slice", b.off, b.off+n).Call("arrayBuffer"))
	if err != nil {
		return 0, err
	}
	got := js.CopyBytesToGo(p, js.Global().Get("Uint8Array").New(buf))
	b.off += int64(got)
	return got, nil
}

func (b *blobReader) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += b.off
	case io.SeekEnd:
		offset += b.size
	}
	if offset < 0 {
		return 0, errors.New("seek before the start")
	}
	b.off = offset
	return offset, nil
}

func (b *blobReader) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, errors.New("negative offset")
	}
	if len(p) == 0 {
		return 0, nil
	}
	var total int
	for len(p) > 0 {
		if off >= b.size {
			return total, io.EOF
		}
		n := min(int64(len(p)), b.size-off, 1<<20)
		buf, err := await(b.blob.Call("slice", off, off+n).Call("arrayBuffer"))
		if err != nil {
			return total, err
		}
		got := js.CopyBytesToGo(p, js.Global().Get("Uint8Array").New(buf))
		total += got
		off += int64(got)
		p = p[got:]
		if got == 0 {
			return total, io.EOF
		}
	}
	return total, nil
}

func (*blobReader) Close() error { return nil }

// jsError is a rejection's reason as an error.
func jsError(e js.Value) error {
	if e.Type() == js.TypeObject && e.Get("message").Type() == js.TypeString {
		return errors.New(e.Get("message").String())
	}
	return errors.New(e.String())
}

// saveFile saves r's data where the user chose with the browser's save
// picker, which writes it whole or not at all, or downloads it where the
// browser has none or the press's user activation is gone.
func (s *surface) saveFile(r driver.SaveRequest, id uint32) {
	answer := func(saved bool, err error) {
		ev := driver.Event{Kind: driver.EventFiles, Count: id, Finished: saved}
		if err != nil {
			ev.Text = err.Error()
		}
		s.engine.Dispatch(ev)
	}
	if r.Opener != nil {
		s.saveStream(r, answer)
		return
	}
	src, err := r.Open()
	var data []byte
	if err == nil {
		data, err = io.ReadAll(src)
		src.Close()
	}
	if err != nil {
		answer(false, err)
		return
	}
	buf := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(buf, data)
	download := func() {
		blob := js.Global().Get("Blob").New([]any{buf}, map[string]any{"type": r.MIME})
		url := js.Global().Get("URL").Call("createObjectURL", blob)
		a := s.doc.Call("createElement", "a")
		a.Set("href", url)
		a.Set("download", r.Name)
		a.Call("click")
		time.AfterFunc(time.Minute, func() { js.Global().Get("URL").Call("revokeObjectURL", url) })
		answer(true, nil)
	}
	picker := js.Global().Get("showSaveFilePicker")
	if picker.Type() != js.TypeFunction {
		download()
		return
	}
	fail := func(e js.Value) { answer(false, jsError(e)) }
	then(picker.Invoke(map[string]any{"suggestedName": r.Name}), func(handle js.Value) {
		then(handle.Call("createWritable"), func(w js.Value) {
			then(w.Call("write", buf), func(js.Value) {
				then(w.Call("close"), func(js.Value) { answer(true, nil) }, fail)
			}, func(e js.Value) {
				w.Call("abort") // leaves the file as it was
				fail(e)
			})
		}, fail)
	}, func(e js.Value) {
		switch errorName(e) {
		case "AbortError":
			answer(false, nil)
		case "SecurityError", "NotAllowedError":
			download()
		default:
			fail(e)
		}
	})
}

// saveStream saves a streaming SaveRequest on the web, invoking showSaveFilePicker
// while user activation is active and only opening r after the user picks a
// destination so cancelling leaves the source unopened and chunks stream without
// buffering the whole file in Wasm memory.
func (s *surface) saveStream(r driver.SaveRequest, answer func(bool, error)) {
	const chunkSize = 256 << 10
	download := func() {
		go func() {
			src, err := r.Open()
			if err != nil {
				answer(false, err)
				return
			}
			defer src.Close()
			parts := js.Global().Get("Array").New()
			buf := make([]byte, chunkSize)
			for {
				n, rerr := src.Read(buf)
				if n > 0 {
					chunk := js.Global().Get("Uint8Array").New(n)
					js.CopyBytesToJS(chunk, buf[:n])
					parts.Call("push", chunk)
				}
				if rerr == io.EOF {
					break
				}
				if rerr != nil {
					answer(false, rerr)
					return
				}
			}
			blob := js.Global().Get("Blob").New(parts, map[string]any{"type": r.MIME})
			u := js.Global().Get("URL").Call("createObjectURL", blob)
			a := s.doc.Call("createElement", "a")
			a.Set("href", u)
			a.Set("download", r.Name)
			a.Call("click")
			time.AfterFunc(time.Minute, func() { js.Global().Get("URL").Call("revokeObjectURL", u) })
			answer(true, nil)
		}()
	}
	picker := js.Global().Get("showSaveFilePicker")
	if picker.Type() != js.TypeFunction {
		download()
		return
	}
	then(picker.Invoke(map[string]any{"suggestedName": r.Name}), func(handle js.Value) {
		go func() {
			w, err := await(handle.Call("createWritable"))
			if err != nil {
				answer(false, err)
				return
			}
			src, err := r.Open()
			if err != nil {
				w.Call("abort")
				answer(false, err)
				return
			}
			defer src.Close()
			buf := make([]byte, chunkSize)
			for {
				n, rerr := src.Read(buf)
				if n > 0 {
					chunk := js.Global().Get("Uint8Array").New(n)
					js.CopyBytesToJS(chunk, buf[:n])
					if _, werr := await(w.Call("write", chunk)); werr != nil {
						w.Call("abort")
						answer(false, werr)
						return
					}
				}
				if rerr == io.EOF {
					break
				}
				if rerr != nil {
					w.Call("abort")
					answer(false, rerr)
					return
				}
			}
			if _, err := await(w.Call("close")); err != nil {
				answer(false, err)
				return
			}
			answer(true, nil)
		}()
	}, func(e js.Value) {
		switch errorName(e) {
		case "AbortError":
			answer(false, nil)
		case "SecurityError", "NotAllowedError":
			download()
		default:
			answer(false, jsError(e))
		}
	})
}
