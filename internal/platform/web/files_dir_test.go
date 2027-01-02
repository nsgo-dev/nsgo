//go:build js && wasm

package web

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"slices"
	"strings"
	"syscall/js"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

type dirTestPlatform struct{ core.ApproxTextEngine }

func (dirTestPlatform) Mount(*driver.MountBatch)  {}
func (dirTestPlatform) RequestFrame()             {}
func (dirTestPlatform) SubmitGPU(driver.GPUFrame) {}

// fakeWebFS creates an in-memory JavaScript implementation of
// FileSystemDirectoryHandle, FileSystemFileHandle, and
// FileSystemWritableFileStream for testing writable picked folders in Wasm.
func fakeWebFS(t *testing.T, opts map[string]any) js.Value {
	t.Helper()
	factory := js.Global().Get("Function").New("opts", `
		opts = opts || {};
		const domErr = (name, message) => {
			const e = new Error(message || name);
			e.name = name;
			return e;
		};
		const log = {
			calls: 0,
			moveCalls: [],
			removeCalls: [],
			aborts: 0,
		};
		const makeBlob = (bytes, modified) => ({
			size: bytes.length,
			lastModified: modified,
			slice(start, end) {
				const sub = bytes.slice(start, end);
				return {
					async arrayBuffer() {
						return sub.buffer.slice(sub.byteOffset, sub.byteOffset + sub.byteLength);
					},
				};
			},
		});
		const makeFileHandle = (node, parentDir) => {
			const h = {
				kind: "file",
				get name() { return node.name; },
				async getFile() {
					log.calls++;
					if (opts.failReadOn && opts.failReadOn === node.name) {
						throw domErr("NotReadableError", "simulated read failure");
					}
					return makeBlob(node.data, node.modified);
				},
				async createWritable() {
					log.calls++;
					const chunks = [];
					let closed = false;
					let aborted = false;
					return {
						async write(data) {
							log.calls++;
							if (closed || aborted) {
								throw domErr("InvalidStateError", "stream is closed");
							}
							if (opts.failWriteOn && opts.failWriteOn === node.name) {
								throw domErr("QuotaExceededError", "simulated write failure");
							}
							const u8 = data instanceof Uint8Array ? data : new Uint8Array(data);
							chunks.push(new Uint8Array(u8));
						},
						async close() {
							log.calls++;
							if (closed || aborted) {
								throw domErr("InvalidStateError", "stream is closed");
							}
							closed = true;
							if (opts.failCloseOn && opts.failCloseOn === node.name) {
								throw domErr("NoModificationAllowedError", "simulated close failure");
							}
							let total = 0;
							for (const c of chunks) total += c.length;
							const out = new Uint8Array(total);
							let off = 0;
							for (const c of chunks) {
								out.set(c, off);
								off += c.length;
							}
							node.data = out;
							node.modified = Date.now();
						},
						async abort() {
							log.calls++;
							aborted = true;
							log.aborts++;
						},
					};
				},
			};
			if (opts.moveMode !== "absent") {
				h.move = async (...args) => {
					log.calls++;
					log.moveCalls.push({kind: "file", from: node.name, argc: args.length, newName: args.length === 1 ? args[0] : args[1]});
					if (opts.moveMode === "unsupported") {
						throw domErr("NotSupportedError", "move is not supported");
					}
					if (opts.moveMode === "denied") {
						throw domErr("NotAllowedError", "move permission denied");
					}
					let destNode, newName;
					if (args.length === 1) {
						destNode = parentDir._node;
						newName = args[0];
					} else {
						destNode = args[0]._node;
						newName = args[1];
					}
					if (!destNode || destNode.kind !== "directory") {
						throw domErr("TypeError", "invalid destination");
					}
					const existing = destNode.children.get(newName);
					if (existing && existing.kind === "directory") {
						throw domErr("InvalidModificationError", "target is a directory");
					}
					parentDir._node.children.delete(node.name);
					node.name = newName;
					destNode.children.set(newName, node);
					parentDir = destNode._handle;
				};
			}
			return h;
		};
		const makeDirHandle = (node) => {
			const h = {
				kind: "directory",
				_node: node,
				get name() { return node.name; },
				values() {
					log.calls++;
					const items = [];
					for (const child of node.children.values()) {
						items.push(child.kind === "directory" ? child._handle : makeFileHandle(child, h));
					}
					let i = 0;
					return {
						async next() {
							if (i >= items.length) return {done: true, value: undefined};
							return {done: false, value: items[i++]};
						},
					};
				},
				async getFileHandle(name, options) {
					log.calls++;
					const existing = node.children.get(name);
					if (existing) {
						if (existing.kind !== "file") {
							throw domErr("TypeMismatchError", name + " is a directory");
						}
						return makeFileHandle(existing, h);
					}
					if (!options || !options.create) {
						throw domErr("NotFoundError", name + " not found");
					}
					const child = {kind: "file", name, data: new Uint8Array(0), modified: Date.now()};
					node.children.set(name, child);
					return makeFileHandle(child, h);
				},
				async getDirectoryHandle(name, options) {
					log.calls++;
					const existing = node.children.get(name);
					if (existing) {
						if (existing.kind !== "directory") {
							throw domErr("TypeMismatchError", name + " is a file");
						}
						return existing._handle;
					}
					if (!options || !options.create) {
						throw domErr("NotFoundError", name + " not found");
					}
					const child = {kind: "directory", name, children: new Map()};
					child._handle = makeDirHandle(child);
					node.children.set(name, child);
					return child._handle;
				},
				async removeEntry(name, options) {
					log.calls++;
					const recursive = !!(options && options.recursive);
					log.removeCalls.push({dir: node.name, name, recursive});
					const existing = node.children.get(name);
					if (!existing) {
						throw domErr("NotFoundError", name + " not found");
					}
					if (existing.kind === "directory" && existing.children.size > 0 && !recursive) {
						throw domErr("InvalidModificationError", "directory not empty");
					}
					node.children.delete(name);
				},
			};
			if (opts.permissionState && opts.permissionState !== "none") {
				h.queryPermission = async (desc) => {
					log.calls++;
					if (opts.permissionState === "reject") {
						throw domErr("NotAllowedError", "permission check failed");
					}
					return opts.permissionState;
				};
			}
			if (opts.dirMoveMode === "unsupported") {
				h.move = async (...args) => {
					log.calls++;
					log.moveCalls.push({kind: "directory", from: node.name, argc: args.length});
					throw domErr("NotSupportedError", "directory move is not supported");
				};
			}
			return h;
		};
		const rootNode = {kind: "directory", name: opts.name || "picked", children: new Map()};
		rootNode._handle = makeDirHandle(rootNode);
		return {root: rootNode._handle, log, opts};
	`)
	return factory.Invoke(opts)
}

func startPickSurface(t *testing.T) (*surface, chan driver.Event) {
	t.Helper()
	events := make(chan driver.Event, 8)
	e := engine.Start(dirTestPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) {
			if ev.Kind == driver.EventFiles {
				events <- ev
			}
		},
	})
	t.Cleanup(func() { e.Close() })
	return &surface{engine: e, doc: js.Global().Get("document")}, events
}

func pickDirWith(t *testing.T, s *surface, events chan driver.Event, r driver.DirectoriesRequest) ([]driver.Directory, string) {
	t.Helper()
	s.pickDirectories(r, 42)
	select {
	case ev := <-events:
		if ev.Count != 42 {
			t.Fatalf("event Count = %d, want 42", ev.Count)
		}
		if ev.Text != "" {
			return nil, ev.Text
		}
		dirs, _ := ev.Data.([]driver.Directory)
		return driver.FinishDirectories(r, dirs), ""
	case <-time.After(5 * time.Second):
		t.Fatal("pickDirectories never answered")
		return nil, ""
	}
}

func stubShowDirectoryPicker(t *testing.T, fn js.Value) {
	t.Helper()
	g := js.Global()
	had := g.Call("hasOwnProperty", "showDirectoryPicker").Bool()
	prev := g.Get("showDirectoryPicker")
	t.Cleanup(func() {
		if had {
			g.Set("showDirectoryPicker", prev)
		} else {
			g.Delete("showDirectoryPicker")
		}
	})
	if fn.IsUndefined() {
		g.Delete("showDirectoryPicker")
	} else {
		g.Set("showDirectoryPicker", fn)
	}
}

func TestWebPickDirectoriesModeAndPermissions(t *testing.T) {
	s, events := startPickSurface(t)

	// Record the mode passed to showDirectoryPicker.
	var gotModes []string
	var nextHandle js.Value
	var nextReject js.Value
	picker := js.FuncOf(func(_ js.Value, args []js.Value) any {
		mode := ""
		if len(args) > 0 && args[0].Type() == js.TypeObject {
			mode = args[0].Get("mode").String()
		}
		gotModes = append(gotModes, mode)
		if !nextReject.IsUndefined() {
			rej := nextReject
			nextReject = js.Undefined()
			return js.Global().Get("Promise").Call("reject", rej)
		}
		return js.Global().Get("Promise").Call("resolve", nextHandle)
	})
	defer picker.Release()
	stubShowDirectoryPicker(t, picker.Value)

	// 1. Write: false requests mode "read" and enforces fs.ErrPermission on writes.
	fsRO := fakeWebFS(t, map[string]any{"name": "readonly", "permissionState": "granted"})
	nextHandle = fsRO.Get("root")
	dirs, errText := pickDirWith(t, s, events, driver.DirectoriesRequest{Limit: 1, Write: false})
	if errText != "" || len(dirs) != 1 {
		t.Fatalf("read pick = %v, %q", dirs, errText)
	}
	if dirs[0].Name != "readonly" || dirs[0].Writable {
		t.Fatalf("read pick dir = %+v, want Writable=false", dirs[0])
	}
	if _, err := dirs[0].Create("a.txt"); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Create on read-only dir = %v, want ErrPermission", err)
	}
	if err := dirs[0].Mkdir("sub"); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Mkdir on read-only dir = %v, want ErrPermission", err)
	}
	if err := dirs[0].Rename("a", "b"); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Rename on read-only dir = %v, want ErrPermission", err)
	}
	if err := dirs[0].Remove("a"); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("Remove on read-only dir = %v, want ErrPermission", err)
	}

	// 2. Write: true requests mode "readwrite" and grants Writable when queryPermission is "granted".
	fsRW := fakeWebFS(t, map[string]any{"name": "writable", "permissionState": "granted"})
	nextHandle = fsRW.Get("root")
	dirs, errText = pickDirWith(t, s, events, driver.DirectoriesRequest{Limit: 1, Write: true})
	if errText != "" || len(dirs) != 1 || !dirs[0].Writable {
		t.Fatalf("write pick (granted) = %+v, %q; want Writable=true", dirs, errText)
	}

	// 3. Write: true without queryPermission still trusts showDirectoryPicker({mode: "readwrite"}).
	fsNoQuery := fakeWebFS(t, map[string]any{"name": "noquery", "permissionState": "none"})
	nextHandle = fsNoQuery.Get("root")
	dirs, errText = pickDirWith(t, s, events, driver.DirectoriesRequest{Limit: 1, Write: true})
	if errText != "" || len(dirs) != 1 || !dirs[0].Writable {
		t.Fatalf("write pick (no queryPermission) = %+v, %q; want Writable=true", dirs, errText)
	}

	// 4. Write: true when queryPermission returns "denied", "prompt", or rejects enforces read-only.
	for _, state := range []string{"denied", "prompt", "reject"} {
		f := fakeWebFS(t, map[string]any{"name": state, "permissionState": state})
		nextHandle = f.Get("root")
		dirs, errText = pickDirWith(t, s, events, driver.DirectoriesRequest{Limit: 1, Write: true})
		if errText != "" || len(dirs) != 1 || dirs[0].Writable {
			t.Fatalf("write pick (queryPermission=%s) = %+v, %q; want Writable=false", state, dirs, errText)
		}
		if _, err := dirs[0].Create("denied.txt"); !errors.Is(err, fs.ErrPermission) {
			t.Errorf("Create with queryPermission=%s = %v, want ErrPermission", state, err)
		}
	}

	// 5. AbortError reports cancel (no error, no dirs).
	makeDOMError := js.Global().Get("Function").New("name", "msg", `const e = new Error(msg); e.name = name; return e;`)
	nextReject = makeDOMError.Invoke("AbortError", "user aborted")
	dirs, errText = pickDirWith(t, s, events, driver.DirectoriesRequest{Limit: 1, Write: true})
	if errText != "" || len(dirs) != 0 {
		t.Fatalf("AbortError pick = %+v, %q; want empty cancel", dirs, errText)
	}

	// 6. NotAllowedError reports permission denial cleanly.
	nextReject = makeDOMError.Invoke("NotAllowedError", "write access denied")
	dirs, errText = pickDirWith(t, s, events, driver.DirectoriesRequest{Limit: 1, Write: true})
	if errText == "" || !strings.Contains(errText, "write access denied") || len(dirs) != 0 {
		t.Fatalf("NotAllowedError pick = %+v, %q; want permission error", dirs, errText)
	}

	wantModes := []string{"read", "readwrite", "readwrite", "readwrite", "readwrite", "readwrite", "readwrite", "readwrite"}
	if !slices.Equal(gotModes, wantModes) {
		t.Errorf("showDirectoryPicker modes = %q, want %q", gotModes, wantModes)
	}

	// 7. Fallback without showDirectoryPicker (<input webkitdirectory>) stays read-only with ErrUnsupported.
	stubShowDirectoryPicker(t, js.Undefined())
	fakeDoc := js.Global().Get("Function").New(`
		const doc = {};
		doc.createElement = () => {
			let onChange;
			return {
				set type(v) {},
				set webkitdirectory(v) {},
				files: [{
					name: "note.txt",
					size: 2,
					lastModified: 1700000000000,
					webkitRelativePath: "fallback/note.txt",
					slice(a, b) {
						const u8 = new Uint8Array([104, 105]).slice(a, b);
						return { async arrayBuffer() { return u8.buffer.slice(u8.byteOffset, u8.byteOffset + u8.byteLength); } };
					},
				}],
				addEventListener(name, fn) { if (name === "change") onChange = fn; },
				click() { if (onChange) onChange(); },
			};
		};
		return doc;
	`).Invoke()
	sFallback := &surface{engine: s.engine, doc: fakeDoc}
	dirs, errText = pickDirWith(t, sFallback, events, driver.DirectoriesRequest{Limit: 1, Write: true})
	if errText != "" || len(dirs) != 1 || dirs[0].Writable {
		t.Fatalf("fallback pick = %+v, %q; want read-only dir", dirs, errText)
	}
	if got, err := fs.ReadFile(dirs[0], "note.txt"); err != nil || string(got) != "hi" {
		t.Fatalf("fallback ReadFile = %q, %v", got, err)
	}
	if _, err := dirs[0].Create("new.txt"); !errors.Is(err, errors.ErrUnsupported) {
		t.Errorf("Create on webkitdirectory fallback = %v, want ErrUnsupported", err)
	}
}

func TestWebPickedDirectoryWriteOperations(t *testing.T) {
	f := fakeWebFS(t, map[string]any{"name": "workspace", "moveMode": "native", "dirMoveMode": "unsupported"})
	d := driver.FinishDirectory(driver.Directory{
		Name:     "workspace",
		FS:       driver.FolderFS(handles{}, driver.FolderEntry{Handle: webHandle{handle: f.Get("root")}}),
		Writable: true,
	}, true)
	if !d.Writable {
		t.Fatal("directory is not Writable")
	}

	// Mkdir: top-level, nested, duplicate (ErrExist), missing parent (ErrNotExist).
	if err := d.Mkdir("sub"); err != nil {
		t.Fatalf("Mkdir(sub): %v", err)
	}
	if err := d.Mkdir("sub"); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("Mkdir(sub) twice = %v, want ErrExist", err)
	}
	if err := d.Mkdir("sub/nested"); err != nil {
		t.Fatalf("Mkdir(sub/nested): %v", err)
	}
	if err := d.Mkdir("missing/child"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Mkdir(missing/child) = %v, want ErrNotExist", err)
	}

	// Create + multi-write + chunked write (> webWriteChunk) + readback + Stat.
	w, err := d.Create("sub/hello.txt")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := io.WriteString(w, "hello, "); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "web!"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Closing twice is a safe no-op.
	if err := w.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := io.WriteString(w, "after close"); !errors.Is(err, fs.ErrClosed) {
		t.Fatalf("Write after Close = %v, want ErrClosed", err)
	}
	if got, err := fs.ReadFile(d, "sub/hello.txt"); err != nil || string(got) != "hello, web!" {
		t.Fatalf("ReadFile = %q, %v", got, err)
	}
	if info, err := d.Stat("sub/hello.txt"); err != nil || info.Size() != int64(len("hello, web!")) {
		t.Fatalf("Stat = %v, %v; want size %d", info, err, len("hello, web!"))
	}

	// Large file spanning multiple webWriteChunk buffers.
	large := bytes.Repeat([]byte("0123456789abcdef"), (webWriteChunk/16)+10)
	w, err = d.Create("sub/large.bin")
	if err != nil {
		t.Fatal(err)
	}
	if n, err := w.Write(large); err != nil || n != len(large) {
		t.Fatalf("Write(large) = %d, %v", n, err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := fs.ReadFile(d, "sub/large.bin"); err != nil || !bytes.Equal(got, large) {
		t.Fatalf("ReadFile(large) len=%d, err=%v; want len=%d", len(got), err, len(large))
	}

	// Truncating an existing file updates Stat size immediately.
	w, err = d.Create("sub/hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "ok"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := fs.ReadFile(d, "sub/hello.txt"); err != nil || string(got) != "ok" {
		t.Fatalf("truncated ReadFile = %q, %v", got, err)
	}
	if info, err := d.Stat("sub/hello.txt"); err != nil || info.Size() != 2 {
		t.Fatalf("truncated Stat size = %d, %v; want 2", info.Size(), err)
	}

	// Create inside a file or over a directory fails; Mkdir over a file fails.
	if _, err := d.Create("sub/hello.txt/child"); err == nil {
		t.Error("Create inside a file succeeded")
	}
	if _, err := d.Create("sub"); err == nil {
		t.Error("Create over a directory succeeded")
	}
	if err := d.Mkdir("sub/hello.txt"); !errors.Is(err, fs.ErrExist) {
		t.Errorf("Mkdir over existing file = %v, want ErrExist", err)
	}

	// Write failure aborts stream and preserves prior file contents.
	f.Get("opts").Set("failWriteOn", "hello.txt")
	w, err = d.Create("sub/hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "corrupt"); err == nil {
		t.Fatal("Write with simulated failure succeeded")
	}
	if aborts := f.Get("log").Get("aborts").Int(); aborts != 1 {
		t.Errorf("stream abort count = %d, want 1", aborts)
	}
	if err := w.Close(); err == nil {
		t.Error("Close after failed Write returned nil")
	}
	f.Get("opts").Set("failWriteOn", "")
	if got, err := fs.ReadFile(d, "sub/hello.txt"); err != nil || string(got) != "ok" {
		t.Fatalf("file after aborted write = %q, %v; want %q", got, err, "ok")
	}

	// Close failure propagates error.
	f.Get("opts").Set("failCloseOn", "hello.txt")
	w, err = d.Create("sub/hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "pending"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err == nil {
		t.Error("Close with simulated failure succeeded")
	}
	f.Get("opts").Set("failCloseOn", "")

	// Remove: file, missing file (ErrNotExist), non-empty dir refused, empty dir removed with recursive:false.
	if err := d.Remove("sub/large.bin"); err != nil {
		t.Fatalf("Remove(sub/large.bin): %v", err)
	}
	if err := d.Remove("sub/large.bin"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Remove missing file = %v, want ErrNotExist", err)
	}
	if err := d.Remove("sub"); err == nil {
		t.Fatal("Remove of non-empty directory succeeded")
	}
	if err := d.Remove("sub/nested"); err != nil {
		t.Fatalf("Remove empty dir: %v", err)
	}
	removeCalls := f.Get("log").Get("removeCalls")
	if removeCalls.Length() != 2 {
		t.Fatalf("removeEntry calls = %d, want 2", removeCalls.Length())
	}
	for i := range removeCalls.Length() {
		if removeCalls.Index(i).Get("recursive").Bool() {
			t.Errorf("removeEntry call %d passed recursive=true, want false", i)
		}
	}

	// Path traversal and invalid paths are rejected before touching JS handles.
	callsBefore := f.Get("log").Get("calls").Int()
	for _, bad := range []string{"", ".", "..", "../escape", "sub/../escape", "/abs", "sub/"} {
		if _, err := d.Create(bad); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("Create(%q) = %v, want ErrInvalid", bad, err)
		}
		if err := d.Mkdir(bad); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("Mkdir(%q) = %v, want ErrInvalid", bad, err)
		}
		if err := d.Rename(bad, "sub/ok"); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("Rename(%q, ok) = %v, want ErrInvalid", bad, err)
		}
		if err := d.Rename("sub/hello.txt", bad); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("Rename(ok, %q) = %v, want ErrInvalid", bad, err)
		}
		if err := d.Remove(bad); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("Remove(%q) = %v, want ErrInvalid", bad, err)
		}
	}
	if callsAfter := f.Get("log").Get("calls").Int(); callsAfter != callsBefore {
		t.Errorf("invalid paths triggered %d JS handle calls, want 0", callsAfter-callsBefore)
	}

	if err := fstest.TestFS(d, "sub/hello.txt"); err != nil {
		t.Fatalf("fstest.TestFS: %v", err)
	}
}

func TestWebPickedDirectoryRenameNativeAndFallback(t *testing.T) {
	runScenario := func(t *testing.T, opts map[string]any, wantNativeFileMoves int) {
		t.Helper()
		f := fakeWebFS(t, opts)
		d := driver.FinishDirectory(driver.Directory{
			Name:     "rename-root",
			FS:       driver.FolderFS(handles{}, driver.FolderEntry{Handle: webHandle{handle: f.Get("root")}}),
			Writable: true,
		}, true)
		writeFile := func(name, body string) {
			t.Helper()
			w, err := d.Create(name)
			if err != nil {
				t.Fatalf("Create(%q): %v", name, err)
			}
			if _, err := io.WriteString(w, body); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
		}
		if err := d.Mkdir("src"); err != nil {
			t.Fatal(err)
		}
		if err := d.Mkdir("dst"); err != nil {
			t.Fatal(err)
		}
		writeFile("src/a.part", "payload-1")
		writeFile("src/a.txt", "stale")

		// Same-directory rename replacing existing file.
		if err := d.Rename("src/a.part", "src/a.txt"); err != nil {
			t.Fatalf("same-dir Rename: %v", err)
		}
		if got, err := fs.ReadFile(d, "src/a.txt"); err != nil || string(got) != "payload-1" {
			t.Fatalf("renamed file = %q, %v", got, err)
		}
		if _, err := d.Stat("src/a.part"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("old name Stat = %v, want ErrNotExist", err)
		}

		// Self-rename is a no-op; missing source fails with ErrNotExist.
		if err := d.Rename("src/a.txt", "src/a.txt"); err != nil {
			t.Fatalf("self Rename: %v", err)
		}
		if err := d.Rename("src/missing", "src/other"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("missing source Rename = %v, want ErrNotExist", err)
		}

		// Cross-directory file rename replacing an existing file in dst.
		writeFile("dst/final.txt", "old-dest")
		if err := d.Rename("src/a.txt", "dst/final.txt"); err != nil {
			t.Fatalf("cross-dir file Rename: %v", err)
		}
		if got, err := fs.ReadFile(d, "dst/final.txt"); err != nil || string(got) != "payload-1" {
			t.Fatalf("cross-dir moved file = %q, %v", got, err)
		}
		if _, err := d.Stat("src/a.txt"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("old cross-dir file Stat = %v, want ErrNotExist", err)
		}

		// Renaming a file over a directory fails with ErrExist.
		if err := d.Rename("dst/final.txt", "src"); !errors.Is(err, fs.ErrExist) {
			t.Fatalf("Rename file over dir = %v, want ErrExist", err)
		}

		// Directory rename (with nested subdir & files), same-dir and cross-dir.
		if err := d.Mkdir("dst/nested"); err != nil {
			t.Fatal(err)
		}
		writeFile("dst/nested/deep.txt", "deep-data")
		if err := d.Rename("dst", "dst/sub"); !errors.Is(err, fs.ErrInvalid) {
			t.Fatalf("Rename dir into itself = %v, want ErrInvalid", err)
		}
		if err := d.Rename("dst", "renamed"); err != nil {
			t.Fatalf("same-dir directory Rename: %v", err)
		}
		if got, err := fs.ReadFile(d, "renamed/final.txt"); err != nil || string(got) != "payload-1" {
			t.Fatalf("renamed dir file = %q, %v", got, err)
		}
		if got, err := fs.ReadFile(d, "renamed/nested/deep.txt"); err != nil || string(got) != "deep-data" {
			t.Fatalf("renamed dir nested file = %q, %v", got, err)
		}
		if _, err := d.Stat("dst"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("old dir Stat = %v, want ErrNotExist", err)
		}
		if err := d.Rename("renamed", "src/moved"); err != nil {
			t.Fatalf("cross-dir directory Rename: %v", err)
		}
		if got, err := fs.ReadFile(d, "src/moved/nested/deep.txt"); err != nil || string(got) != "deep-data" {
			t.Fatalf("cross-dir moved dir nested file = %q, %v", got, err)
		}
		if _, err := d.Stat("renamed"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("old moved dir Stat = %v, want ErrNotExist", err)
		}

		moveCalls := f.Get("log").Get("moveCalls")
		fileMoves := 0
		for i := range moveCalls.Length() {
			if moveCalls.Index(i).Get("kind").String() == "file" {
				fileMoves++
			}
		}
		if fileMoves != wantNativeFileMoves {
			t.Errorf("file move() calls = %d, want %d", fileMoves, wantNativeFileMoves)
		}
	}

	t.Run("native_move", func(t *testing.T) {
		runScenario(t, map[string]any{"moveMode": "native", "dirMoveMode": "unsupported"}, 2)
	})
	t.Run("fallback_no_move", func(t *testing.T) {
		runScenario(t, map[string]any{"moveMode": "absent"}, 0)
	})
	t.Run("fallback_not_supported", func(t *testing.T) {
		runScenario(t, map[string]any{"moveMode": "unsupported", "dirMoveMode": "unsupported"}, 2)
	})

	t.Run("move_permission_denied_no_fallback", func(t *testing.T) {
		f := fakeWebFS(t, map[string]any{"moveMode": "denied"})
		d := driver.FinishDirectory(driver.Directory{
			Name:     "denied-root",
			FS:       driver.FolderFS(handles{}, driver.FolderEntry{Handle: webHandle{handle: f.Get("root")}}),
			Writable: true,
		}, true)
		w, err := d.Create("keep.txt")
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, "safe")
		w.Close()
		if err := d.Rename("keep.txt", "gone.txt"); !errors.Is(err, fs.ErrPermission) {
			t.Fatalf("denied Rename = %v, want ErrPermission", err)
		}
		if got, err := fs.ReadFile(d, "keep.txt"); err != nil || string(got) != "safe" {
			t.Fatalf("source after denied Rename = %q, %v", got, err)
		}
		if _, err := d.Stat("gone.txt"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("dest after denied Rename = %v, want ErrNotExist", err)
		}
	})

	t.Run("fallback_dir_copy_failure_cleans_up", func(t *testing.T) {
		f := fakeWebFS(t, map[string]any{"moveMode": "absent"})
		d := driver.FinishDirectory(driver.Directory{
			Name:     "cleanup-root",
			FS:       driver.FolderFS(handles{}, driver.FolderEntry{Handle: webHandle{handle: f.Get("root")}}),
			Writable: true,
		}, true)
		if err := d.Mkdir("orig"); err != nil {
			t.Fatal(err)
		}
		w, err := d.Create("orig/fail.txt")
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, "precious")
		w.Close()

		f.Get("opts").Set("failReadOn", "fail.txt")
		if err := d.Rename("orig", "copy"); err == nil {
			t.Fatal("directory Rename succeeded despite read error")
		}
		f.Get("opts").Set("failReadOn", "")
		if got, err := fs.ReadFile(d, "orig/fail.txt"); err != nil || string(got) != "precious" {
			t.Fatalf("source dir damaged after failed copy: %q, %v", got, err)
		}
		if _, err := d.Stat("copy"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("partial destination dir left behind: %v", err)
		}
	})
}
