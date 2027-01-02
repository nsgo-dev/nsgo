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

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// newMockFSDir returns a JS FileSystemDirectoryHandle backed by an in-memory
// tree with configurable move, permission, name-rewriting, and stream failure
// hooks.
func newMockFSDir(t *testing.T, rootName string, opts map[string]any) js.Value {
	t.Helper()
	factory := js.Global().Get("Function").New("rootName", "opts", `
		const o = opts || {};
		const fileMove = o.fileMove !== undefined ? o.fileMove : "native"; // "native" | "none" | "unsupported"
		const dirMove = o.dirMove !== undefined ? o.dirMove : "none";      // "native" | "none" | "unsupported"
		const permState = o.permState;                                     // "granted" | "prompt" | "denied" | "reject" | undefined
		const hasQueryPerm = o.hasQueryPerm !== undefined ? o.hasQueryPerm : true;
		const renamedNames = o.renamedNames || {};
		const state = {
			failWriteAt: o.failWriteAt || 0,
			failClose: !!o.failClose,
			failRemove: o.failRemove || "",
			failWriteName: o.failWriteName || "",
			writeCount: 0,
			abortedCount: 0,
			moveCalls: 0,
		};

		function domErr(name, msg) {
			const e = new Error(msg || name);
			e.name = name;
			return e;
		}

		function checkName(name) {
			if (typeof name !== "string" || name === "" || name === "." || name === ".." || name.includes("/") || name.includes("\\")) {
				throw new TypeError("Name is not allowed.");
			}
		}

		function makeFileNode(name, bytes) {
			return { kind: "file", name, data: bytes || new Uint8Array(0), lastModified: Date.now() };
		}

		function makeDirNode(name) {
			return { kind: "directory", name, children: new Map() };
		}

		function makeFileHandle(node, parent) {
			const h = {
				kind: "file",
				get name() { return node.name; },
				async getFile() {
					if (parent && parent.children.get(node.name) !== node) {
						throw domErr("NotFoundError", "file not found");
					}
					return new File([node.data], node.name, { lastModified: node.lastModified });
				},
				async createWritable() {
					if (parent && parent.children.get(node.name) !== node) {
						throw domErr("NotFoundError", "file not found");
					}
					if (o.denyWrite) {
						throw domErr("NotAllowedError", "write permission denied");
					}
					let chunks = [];
					let closed = false;
					return {
						async write(chunk) {
							if (closed) throw domErr("InvalidStateError", "stream closed");
							state.writeCount++;
							if ((state.failWriteAt > 0 && state.writeCount === state.failWriteAt) || (state.failWriteName && node.name === state.failWriteName)) {
								throw domErr("QuotaExceededError", "simulated write failure");
							}
							if (chunk instanceof Blob) {
								chunks.push(new Uint8Array(await chunk.arrayBuffer()));
							} else if (chunk instanceof Uint8Array) {
								chunks.push(new Uint8Array(chunk));
							} else {
								throw new TypeError("unsupported chunk");
							}
						},
						async close() {
							if (closed) throw domErr("InvalidStateError", "stream closed");
							closed = true;
							if (state.failClose) {
								throw domErr("QuotaExceededError", "simulated close failure");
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
							node.lastModified = Date.now();
						},
						async abort() {
							closed = true;
							chunks = [];
							state.abortedCount++;
						},
					};
				},
			};
			if (fileMove !== "none") {
				h.move = async function(newName) {
					state.moveCalls++;
					if (fileMove === "unsupported") {
						throw domErr("NotSupportedError", "move not supported");
					}
					checkName(newName);
					if (!parent || parent.children.get(node.name) !== node) {
						throw domErr("NotFoundError", "source missing");
					}
					const actual = renamedNames[newName] || newName;
					parent.children.delete(node.name);
					node.name = actual;
					parent.children.set(actual, node);
				};
			}
			return h;
		}

		function makeDirHandle(node, parent) {
			const h = {
				kind: "directory",
				get name() { return node.name; },
				_state: state,
				values() {
					const items = Array.from(node.children.values()).map((c) =>
						c.kind === "directory" ? makeDirHandle(c, node) : makeFileHandle(c, node)
					);
					let idx = 0;
					return {
						async next() {
							if (idx >= items.length) return { done: true, value: undefined };
							return { done: false, value: items[idx++] };
						},
					};
				},
				async getFileHandle(name, options) {
					checkName(name);
					const create = !!(options && options.create);
					const actual = create && renamedNames[name] ? renamedNames[name] : name;
					const existing = node.children.get(actual);
					if (existing) {
						if (existing.kind !== "file") throw domErr("TypeMismatchError", "is a directory");
						return makeFileHandle(existing, node);
					}
					if (!create) throw domErr("NotFoundError", "file not found");
					const f = makeFileNode(actual, new Uint8Array(0));
					node.children.set(actual, f);
					return makeFileHandle(f, node);
				},
				async getDirectoryHandle(name, options) {
					checkName(name);
					const create = !!(options && options.create);
					const actual = create && renamedNames[name] ? renamedNames[name] : name;
					const existing = node.children.get(actual);
					if (existing) {
						if (existing.kind !== "directory") throw domErr("TypeMismatchError", "not a directory");
						return makeDirHandle(existing, node);
					}
					if (!create) throw domErr("NotFoundError", "directory not found");
					const d = makeDirNode(actual);
					node.children.set(actual, d);
					return makeDirHandle(d, node);
				},
				async removeEntry(name, options) {
					checkName(name);
					if (state.failRemove && name === state.failRemove) {
						throw domErr("NotAllowedError", "simulated remove failure");
					}
					const existing = node.children.get(name);
					if (!existing) throw domErr("NotFoundError", "entry not found");
					const recursive = !!(options && options.recursive);
					if (existing.kind === "directory" && existing.children.size > 0 && !recursive) {
						throw domErr("InvalidModificationError", "directory not empty");
					}
					node.children.delete(name);
				},
			};
			if (hasQueryPerm) {
				h.queryPermission = async function(desc) {
					if (permState === "reject") {
						throw domErr("SecurityError", "queryPermission rejected");
					}
					if (permState !== undefined) return permState;
					return (desc && desc.mode === "readwrite") ? "granted" : "granted";
				};
			}
			if (dirMove !== "none") {
				h.move = async function(newName) {
					state.moveCalls++;
					if (dirMove === "unsupported") {
						throw domErr("NotSupportedError", "directory move not supported");
					}
					checkName(newName);
					if (!parent || parent.children.get(node.name) !== node) {
						throw domErr("NotFoundError", "source missing");
					}
					const actual = renamedNames[newName] || newName;
					parent.children.delete(node.name);
					node.name = actual;
					parent.children.set(actual, node);
				};
			}
			return h;
		}

		return makeDirHandle(makeDirNode(rootName), null);
	`)
	return factory.Invoke(rootName, opts)
}

func TestPickDirectoriesWriteGrant(t *testing.T) {
	g := js.Global()
	orig := g.Get("showDirectoryPicker")
	t.Cleanup(func() {
		if orig.IsUndefined() {
			g.Delete("showDirectoryPicker")
		} else {
			g.Set("showDirectoryPicker", orig)
		}
	})

	events := make(chan driver.Event, 8)
	dispatch := func(ev driver.Event) { events <- ev }
	next := func() driver.Event {
		t.Helper()
		select {
		case ev := <-events:
			return ev
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for directory picker event")
			return driver.Event{}
		}
	}

	var lastMode string
	var mockResp func() js.Value
	pickerFn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		lastMode = ""
		if len(args) > 0 && args[0].Type() == js.TypeObject {
			lastMode = args[0].Get("mode").String()
		}
		return mockResp()
	})
	defer pickerFn.Release()
	g.Set("showDirectoryPicker", pickerFn)

	// 1. Write: true passes mode "readwrite" and yields a Writable directory when granted.
	root := newMockFSDir(t, "project", map[string]any{"permState": "granted"})
	mockResp = func() js.Value { return g.Get("Promise").Call("resolve", root) }
	pickDirectories(driver.DirectoriesRequest{Write: true}, 1, nil, dispatch)
	ev := next()
	if ev.Count != 1 || ev.Text != "" {
		t.Fatalf("write pick event = %+v", ev)
	}
	if lastMode != "readwrite" {
		t.Fatalf("showDirectoryPicker mode = %q, want readwrite", lastMode)
	}
	dirs := driver.FinishDirectories(driver.DirectoriesRequest{Write: true}, ev.Data.([]driver.Directory))
	if len(dirs) != 1 || dirs[0].Name != "project" || !dirs[0].Writable {
		t.Fatalf("picked dirs = %+v, want writable project", dirs)
	}

	// 2. Write: true with denied/prompt/rejected queryPermission yields Writable: false -> fs.ErrPermission.
	for _, perm := range []string{"prompt", "denied", "reject"} {
		deniedRoot := newMockFSDir(t, "ro", map[string]any{"permState": perm})
		mockResp = func() js.Value { return g.Get("Promise").Call("resolve", deniedRoot) }
		pickDirectories(driver.DirectoriesRequest{Write: true}, 2, nil, dispatch)
		ev = next()
		dirs = driver.FinishDirectories(driver.DirectoriesRequest{Write: true}, ev.Data.([]driver.Directory))
		if len(dirs) != 1 || dirs[0].Writable {
			t.Fatalf("perm=%q picked dirs = %+v, want Writable=false", perm, dirs)
		}
		if _, err := dirs[0].Create("a.txt"); !errors.Is(err, fs.ErrPermission) {
			t.Fatalf("perm=%q Create = %v, want fs.ErrPermission", perm, err)
		}
	}

	// 3. Write: true when queryPermission is absent treats resolved showDirectoryPicker(readwrite) as Writable.
	noQueryRoot := newMockFSDir(t, "legacy", map[string]any{"hasQueryPerm": false})
	mockResp = func() js.Value { return g.Get("Promise").Call("resolve", noQueryRoot) }
	pickDirectories(driver.DirectoriesRequest{Write: true}, 3, nil, dispatch)
	ev = next()
	dirs = driver.FinishDirectories(driver.DirectoriesRequest{Write: true}, ev.Data.([]driver.Directory))
	if len(dirs) != 1 || !dirs[0].Writable {
		t.Fatalf("no queryPermission dirs = %+v, want Writable=true", dirs)
	}

	// 4. Write: false passes mode "read", yields Writable: false, and refuses writes with fs.ErrPermission.
	mockResp = func() js.Value { return g.Get("Promise").Call("resolve", root) }
	pickDirectories(driver.DirectoriesRequest{Write: false}, 4, nil, dispatch)
	ev = next()
	if lastMode != "read" {
		t.Fatalf("read-only mode = %q, want read", lastMode)
	}
	dirs = driver.FinishDirectories(driver.DirectoriesRequest{Write: false}, ev.Data.([]driver.Directory))
	if len(dirs) != 1 || dirs[0].Writable {
		t.Fatalf("read-only dirs = %+v, want Writable=false", dirs)
	}
	if _, err := dirs[0].Create("x"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Create on read-only pick = %v, want fs.ErrPermission", err)
	}

	// 5. AbortError cancels cleanly (no error, no dirs).
	mockResp = func() js.Value {
		err := g.Get("DOMException").New("cancelled", "AbortError")
		return g.Get("Promise").Call("reject", err)
	}
	pickDirectories(driver.DirectoriesRequest{Write: true}, 5, nil, dispatch)
	ev = next()
	if ev.Count != 5 || ev.Text != "" || len(ev.Data.([]driver.Directory)) != 0 {
		t.Fatalf("abort event = %+v, want empty cancelled event", ev)
	}

	// 6. Missing showDirectoryPicker falls back to read-only TreeFS where writes return ErrUnsupported.
	g.Delete("showDirectoryPicker")
	fallbackCalled := false
	pickDirectories(driver.DirectoriesRequest{Write: true}, 6, func(answer func([]driver.Directory, error)) {
		fallbackCalled = true
		answer([]driver.Directory{{Name: "fallback", FS: driver.TreeFS(nil)}}, nil)
	}, dispatch)
	ev = next()
	if !fallbackCalled {
		t.Fatal("fallback picker was not called when showDirectoryPicker is absent")
	}
	dirs = driver.FinishDirectories(driver.DirectoriesRequest{Write: true}, ev.Data.([]driver.Directory))
	if len(dirs) != 1 || dirs[0].Writable {
		t.Fatalf("fallback dirs = %+v, want Writable=false", dirs)
	}
	if _, err := dirs[0].Create("x"); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("Create on fallback TreeFS = %v, want errors.ErrUnsupported", err)
	}
}

func TestHandlesWritableDirectory(t *testing.T) {
	runWriteSuite := func(t *testing.T, fileMove, dirMove string) {
		t.Helper()
		root := newMockFSDir(t, "root", map[string]any{
			"fileMove": fileMove,
			"dirMove":  dirMove,
		})
		d := driver.FinishDirectory(driver.Directory{
			Name:     "root",
			FS:       driver.FolderFS(handles{}, driver.FolderEntry{Handle: handleRef{handle: root}}),
			Writable: true,
		}, true)
		if !d.Writable {
			t.Fatal("directory should be Writable")
		}

		// Mkdir and duplicate Mkdir.
		if err := d.Mkdir("incoming"); err != nil {
			t.Fatalf("Mkdir: %v", err)
		}
		if err := d.Mkdir("incoming"); !errors.Is(err, fs.ErrExist) {
			t.Fatalf("duplicate Mkdir = %v, want ErrExist", err)
		}

		// Create + multi-chunk write (> folderWriteChunk) + Close + Stat + ReadFile.
		bigPayload := bytes.Repeat([]byte("0123456789abcdef"), (folderWriteChunk/16)+37)
		w, err := d.Create("incoming/big.bin")
		if err != nil {
			t.Fatalf("Create big: %v", err)
		}
		if n, err := w.Write(bigPayload); err != nil || n != len(bigPayload) {
			t.Fatalf("Write big = %d, %v", n, err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("Close big: %v", err)
		}
		if info, err := d.Stat("incoming/big.bin"); err != nil || info.Size() != int64(len(bigPayload)) {
			t.Fatalf("Stat big = %v, %v; want size %d", info, err, len(bigPayload))
		}
		if got, err := fs.ReadFile(d, "incoming/big.bin"); err != nil || !bytes.Equal(got, bigPayload) {
			t.Fatalf("ReadFile big mismatch: len=%d err=%v", len(got), err)
		}
		if err := d.Remove("incoming/big.bin"); err != nil {
			t.Fatalf("Remove big: %v", err)
		}

		// Create + write + Close + Stat + ReadFile for the main rename/TestFS file.
		payload := []byte("hello, web world")
		w, err = d.Create("incoming/a.part")
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if n, err := w.Write(payload); err != nil || n != len(payload) {
			t.Fatalf("Write = %d, %v", n, err)
		}
		if err := w.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		// Second Close is a no-op; Write after Close returns fs.ErrClosed.
		if err := w.Close(); err != nil {
			t.Fatalf("second Close: %v", err)
		}
		if _, err := w.Write([]byte("more")); !errors.Is(err, fs.ErrClosed) {
			t.Fatalf("Write after Close = %v, want fs.ErrClosed", err)
		}
		if info, err := d.Stat("incoming/a.part"); err != nil || info.Size() != int64(len(payload)) {
			t.Fatalf("Stat after Create = %v, %v; want size %d", info, err, len(payload))
		}
		if got, err := fs.ReadFile(d, "incoming/a.part"); err != nil || !bytes.Equal(got, payload) {
			t.Fatalf("ReadFile mismatch: len=%d err=%v", len(got), err)
		}

		// Create truncates an existing file and updates Stat size.
		w, err = d.Create("incoming/old")
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, "a longer stale file")
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		w, err = d.Create("incoming/old")
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, "short")
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		if info, err := d.Stat("incoming/old"); err != nil || info.Size() != 5 {
			t.Fatalf("Stat after truncate = %v, %v; want size 5", info, err)
		}
		if got, err := fs.ReadFile(d, "incoming/old"); err != nil || string(got) != "short" {
			t.Fatalf("ReadFile after truncate = %q, %v", got, err)
		}

		// Create with zero bytes truncates to empty.
		w, err = d.Create("incoming/old")
		if err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		if info, err := d.Stat("incoming/old"); err != nil || info.Size() != 0 {
			t.Fatalf("Stat after empty Create = %v, %v; want size 0", info, err)
		}

		// Rename replaces an existing target file in the same folder.
		w, err = d.Create("incoming/a")
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, "stale")
		w.Close()
		if err := d.Rename("incoming/a.part", "incoming/a"); err != nil {
			t.Fatalf("Rename file (mode=%s): %v", fileMove, err)
		}
		if got, err := fs.ReadFile(d, "incoming/a"); err != nil || !bytes.Equal(got, payload) {
			t.Fatalf("renamed file mismatch: len=%d err=%v", len(got), err)
		}
		if _, err := d.Stat("incoming/a.part"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("old file after Rename = %v, want ErrNotExist", err)
		}
		// Same-name rename is a no-op.
		if err := d.Rename("incoming/a", "incoming/a"); err != nil {
			t.Fatalf("same-name Rename: %v", err)
		}

		// Cross-folder rename returns ErrUnsupported.
		if err := d.Mkdir("other"); err != nil {
			t.Fatal(err)
		}
		if err := d.Rename("incoming/a", "other/a"); !errors.Is(err, errors.ErrUnsupported) {
			t.Fatalf("cross-folder Rename = %v, want ErrUnsupported", err)
		}

		// Remove file, missing file, non-empty folder refused, empty folder removed.
		if err := d.Remove("incoming/old"); err != nil {
			t.Fatalf("Remove file: %v", err)
		}
		if err := d.Remove("incoming/old"); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("Remove missing = %v, want ErrNotExist", err)
		}
		if err := d.Remove("incoming"); err == nil {
			t.Fatal("Remove deleted non-empty directory")
		}
		if err := d.Mkdir("incoming/empty"); err != nil {
			t.Fatal(err)
		}
		if err := d.Remove("incoming/empty"); err != nil {
			t.Fatalf("Remove empty dir: %v", err)
		}
		if err := d.Remove("other"); err != nil {
			t.Fatalf("Remove other: %v", err)
		}

		// Directory rename: native when available, ErrUnsupported when absent.
		err = d.Rename("incoming", "done")
		if dirMove == "native" {
			if err != nil {
				t.Fatalf("native directory Rename: %v", err)
			}
			if got, err := fs.ReadFile(d, "done/a"); err != nil || !bytes.Equal(got, payload) {
				t.Fatalf("ReadFile in renamed dir = len %d, %v", len(got), err)
			}
			if _, err := d.Stat("incoming/a"); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("Stat under old dir = %v, want ErrNotExist", err)
			}
		} else {
			if !errors.Is(err, errors.ErrUnsupported) {
				t.Fatalf("directory Rename without move = %v, want ErrUnsupported", err)
			}
			// Original folder remains intact.
			entries, rerr := d.ReadDir("incoming")
			if rerr != nil {
				t.Fatalf("ReadDir after unsupported dir Rename: %v", rerr)
			}
			var names []string
			for _, e := range entries {
				names = append(names, e.Name())
			}
			if !slices.Equal(names, []string{"a"}) {
				t.Fatalf("incoming holds %q, want [a]", names)
			}
		}

		// Path validation: fs.ValidPath rejects invalid paths for every write op.
		for _, bad := range []string{"", ".", "../x", "/abs", "a/../b"} {
			if _, err := d.Create(bad); !errors.Is(err, fs.ErrInvalid) {
				t.Errorf("Create(%q) = %v, want fs.ErrInvalid", bad, err)
			}
			if err := d.Mkdir(bad); !errors.Is(err, fs.ErrInvalid) {
				t.Errorf("Mkdir(%q) = %v, want fs.ErrInvalid", bad, err)
			}
			if err := d.Rename(bad, "ok"); !errors.Is(err, fs.ErrInvalid) {
				t.Errorf("Rename(%q, ok) = %v, want fs.ErrInvalid", bad, err)
			}
			if err := d.Remove(bad); !errors.Is(err, fs.ErrInvalid) {
				t.Errorf("Remove(%q) = %v, want fs.ErrInvalid", bad, err)
			}
		}
		// Web entry-name checks also reject backslashes and NUL bytes.
		activeDir := "incoming"
		if dirMove == "native" {
			activeDir = "done"
		}
		for _, bad := range []string{`a\b`, "bad\x00name"} {
			if _, err := d.Create(bad); !errors.Is(err, fs.ErrInvalid) {
				t.Errorf("Create(%q) = %v, want fs.ErrInvalid", bad, err)
			}
			if err := d.Mkdir(bad); !errors.Is(err, fs.ErrInvalid) {
				t.Errorf("Mkdir(%q) = %v, want fs.ErrInvalid", bad, err)
			}
			if err := d.Rename(activeDir+"/a", activeDir+"/"+bad); !errors.Is(err, fs.ErrInvalid) {
				t.Errorf("Rename(%s/a, %s/%q) = %v, want fs.ErrInvalid", activeDir, activeDir, bad, err)
			}
		}
		if _, err := d.Create(activeDir); err == nil {
			t.Error("Create over directory succeeded")
		}
		if err := fstest.TestFS(d, activeDir+"/a"); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("native-file-move", func(t *testing.T) { runWriteSuite(t, "native", "none") })
	t.Run("fallback-copy-no-move", func(t *testing.T) { runWriteSuite(t, "none", "none") })
	t.Run("fallback-copy-unsupported-move", func(t *testing.T) { runWriteSuite(t, "unsupported", "unsupported") })
	t.Run("native-dir-move", func(t *testing.T) { runWriteSuite(t, "native", "native") })
}

func TestHandlesWriteFailureAbortsAndPreservesOriginal(t *testing.T) {
	root := newMockFSDir(t, "root", map[string]any{"fileMove": "none"})
	d := driver.FinishDirectory(driver.Directory{
		Name:     "root",
		FS:       driver.FolderFS(handles{}, driver.FolderEntry{Handle: handleRef{handle: root}}),
		Writable: true,
	}, true)

	w, err := d.Create("keep.txt")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(w, "original")
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	// Failing a write aborts the stream so Close does not overwrite keep.txt.
	state := root.Get("_state")
	state.Set("failWriteName", "keep.txt")
	w, err = d.Create("keep.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "partial"); err == nil {
		t.Fatal("expected simulated write failure")
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close after aborted write = %v, want nil", err)
	}
	if state.Get("abortedCount").Int() == 0 {
		t.Fatal("writable stream was not aborted after write failure")
	}
	state.Set("failWriteName", "")
	if got, err := fs.ReadFile(d, "keep.txt"); err != nil || string(got) != "original" {
		t.Fatalf("keep.txt after aborted write = %q, %v; want original", got, err)
	}

	// Fallback rename failure leaves original intact and cleans up partial destination.
	state.Set("failWriteName", "dest.txt")
	if err := d.Rename("keep.txt", "dest.txt"); err == nil {
		t.Fatal("expected simulated fallback rename failure")
	}
	state.Set("failWriteName", "")
	if got, err := fs.ReadFile(d, "keep.txt"); err != nil || string(got) != "original" {
		t.Fatalf("keep.txt after failed Rename = %q, %v; want original", got, err)
	}
	if _, err := d.Stat("dest.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("dest.txt left behind after failed Rename: %v", err)
	}

	// Fallback rename removeEntry failure cleans up destination and keeps original.
	state.Set("failRemove", "keep.txt")
	if err := d.Rename("keep.txt", "dest.txt"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Rename with remove failure = %v, want fs.ErrPermission", err)
	}
	state.Set("failRemove", "")
	if got, err := fs.ReadFile(d, "keep.txt"); err != nil || string(got) != "original" {
		t.Fatalf("keep.txt after failed remove = %q, %v; want original", got, err)
	}
	if _, err := d.Stat("dest.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("dest.txt left behind after remove failure: %v", err)
	}

	// Close failure is propagated and does not commit.
	state.Set("failClose", true)
	w, err = d.Create("keep.txt")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(w, "uncommitted")
	if err := w.Close(); err == nil {
		t.Fatal("expected simulated close failure")
	}
	state.Set("failClose", false)
	if got, err := fs.ReadFile(d, "keep.txt"); err != nil || string(got) != "original" {
		t.Fatalf("keep.txt after failed Close = %q, %v; want original", got, err)
	}
}

func TestHandlesNameMismatchAndPermissionErrors(t *testing.T) {
	// Platform rewriting a name is undone and fails with fs.ErrInvalid.
	root := newMockFSDir(t, "root", map[string]any{
		"renamedNames": map[string]any{"bad:name": "bad_name"},
	})
	d := driver.FinishDirectory(driver.Directory{
		Name:     "root",
		FS:       driver.FolderFS(handles{}, driver.FolderEntry{Handle: handleRef{handle: root}}),
		Writable: true,
	}, true)
	if _, err := d.Create("bad:name"); !errors.Is(err, fs.ErrInvalid) || !strings.Contains(err.Error(), "bad_name") {
		t.Fatalf("Create with rewritten name = %v, want fs.ErrInvalid naming bad_name", err)
	}
	if _, err := d.Stat("bad_name"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("rewritten file was left behind: %v", err)
	}

	// Revoked write permission maps NotAllowedError to fs.ErrPermission.
	denied := newMockFSDir(t, "denied", map[string]any{"denyWrite": true})
	dd := driver.FinishDirectory(driver.Directory{
		Name:     "denied",
		FS:       driver.FolderFS(handles{}, driver.FolderEntry{Handle: handleRef{handle: denied}}),
		Writable: true,
	}, true)
	if _, err := dd.Create("secret.txt"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Create with NotAllowedError = %v, want fs.ErrPermission", err)
	}
}

// TestHandlesWritableOPFS exercises handles against a real browser
// FileSystemDirectoryHandle from navigator.storage.getDirectory() when running
// in Chromium via nsgo test -target web.
func TestHandlesWritableOPFS(t *testing.T) {
	nav := js.Global().Get("navigator")
	if !nav.Truthy() {
		t.Skip("no browser navigator")
	}
	storage := nav.Get("storage")
	if !storage.Truthy() || storage.Get("getDirectory").Type() != js.TypeFunction {
		t.Skip("navigator.storage.getDirectory is unavailable")
	}
	opfsRoot, err := awaitFS(storage.Call("getDirectory"))
	if err != nil {
		t.Skipf("OPFS getDirectory unavailable: %v", err)
	}
	subName := "nsgo-web-dir-write-test"
	// Clean any leftover from a previous interrupted run.
	_, _ = awaitFS(opfsRoot.Call("removeEntry", subName, map[string]any{"recursive": true}))
	sub, err := awaitFS(opfsRoot.Call("getDirectoryHandle", subName, map[string]any{"create": true}))
	if err != nil {
		t.Fatalf("OPFS getDirectoryHandle: %v", err)
	}
	t.Cleanup(func() {
		_, _ = awaitFS(opfsRoot.Call("removeEntry", subName, map[string]any{"recursive": true}))
	})

	d := driver.FinishDirectory(driver.Directory{
		Name:     subName,
		FS:       driver.FolderFS(handles{}, driver.FolderEntry{Handle: handleRef{handle: sub}}),
		Writable: true,
	}, true)

	if err := d.Mkdir("incoming"); err != nil {
		t.Fatalf("OPFS Mkdir: %v", err)
	}
	w, err := d.Create("incoming/a.part")
	if err != nil {
		t.Fatalf("OPFS Create: %v", err)
	}
	if _, err := io.WriteString(w, "hello, "); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "web"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("OPFS Close: %v", err)
	}
	if err := d.Rename("incoming/a.part", "incoming/a"); err != nil {
		t.Fatalf("OPFS Rename: %v", err)
	}
	if got, err := fs.ReadFile(d, "incoming/a"); err != nil || string(got) != "hello, web" {
		t.Fatalf("OPFS ReadFile = %q, %v", got, err)
	}
	if err := d.Remove("incoming"); err == nil {
		t.Fatal("OPFS Remove deleted non-empty directory")
	}
	if err := d.Remove("incoming/a"); err != nil {
		t.Fatalf("OPFS Remove file: %v", err)
	}
	if err := d.Remove("incoming"); err != nil {
		t.Fatalf("OPFS Remove empty dir: %v", err)
	}
}
