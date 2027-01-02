package driver

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"
	"time"
)

// A folder picked on Android or the web has no path: the platform lists
// it and opens its files, and FolderFS makes that an fs.FS. Each call
// waits for the platform, so an app reads folders off the engine's
// goroutine, as it does files.

// FolderEntry is a file or folder a folder holds, as its platform lists
// it.
type FolderEntry struct {
	Name string
	Dir  bool
	// Size is a file's length, negative when the platform does not know it.
	Size     int64
	Modified time.Time
	// Handle is what the platform reads it by: a document's ID on
	// Android, a handle on the web.
	Handle any
}

// FolderSource is how a platform reads a folder without a path. Names
// are slash-separated inside the folder, "." for itself.
type FolderSource interface {
	// List lists the folder e at name.
	List(name string, e FolderEntry) ([]FolderEntry, error)
	// Open opens the file e at name.
	Open(name string, e FolderEntry) (io.ReadSeekCloser, error)
}

// FolderMediaSource is implemented by a FolderSource whose files have
// read-only playback URIs (such as Android SAF content:// document URIs)
// that core.Video can stream directly.
type FolderMediaSource interface {
	MediaURI(name string, e FolderEntry) (string, error)
}

// FolderWriteSource is implemented by a FolderSource that also writes into its folder, as Android's document trees do. Each call names the entries FolderFS found; FolderFS checks what exists and the names the platform gave.
type FolderWriteSource interface {
	// Create makes an empty file named name in the folder dir.
	Create(dir FolderEntry, name string) (FolderEntry, error)
	// Mkdir makes a folder named name in the folder dir.
	Mkdir(dir FolderEntry, name string) (FolderEntry, error)
	// OpenWriter opens the file e for writing from its start, truncating it.
	OpenWriter(e FolderEntry) (io.WriteCloser, error)
	// Rename gives e the name name in its folder.
	Rename(e FolderEntry, name string) (FolderEntry, error)
	// Remove removes the file or folder e, with what it holds.
	Remove(e FolderEntry) error
}

// FolderMoveSource is optionally implemented by a FolderWriteSource that can
// move an entry into another folder inside the picked directory or replace an
// existing file directly.
type FolderMoveSource interface {
	// Move moves e into the folder dir under the name name, replacing an
	// existing file there.
	Move(e FolderEntry, dir FolderEntry, name string) (FolderEntry, error)
}

// FolderFS reads the folder root through src. It remembers each listing
// to find what a name opens, and lists a folder afresh whenever it is
// read. When src is a FolderWriteSource, the FS is a FolderWriter too.
func FolderFS(src FolderSource, root FolderEntry) fs.FS {
	root.Name, root.Dir = ".", true
	f := &folderFS{src: src, root: root, listed: map[string][]FolderEntry{}}
	if w, ok := src.(FolderWriteSource); ok {
		return &writableFolderFS{folderFS: f, w: w}
	}
	return f
}

type folderFS struct {
	src  FolderSource
	root FolderEntry

	mu     sync.Mutex
	listed map[string][]FolderEntry // by folder, sorted by name
}

func (f *folderFS) Open(name string) (fs.File, error) {
	e, err := f.entry("open", name)
	if err != nil {
		return nil, err
	}
	if e.Dir {
		return &folderDir{fs: f, name: name, e: e}, nil
	}
	r, err := f.src.Open(name, e)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	file := folderFile{ReadSeekCloser: r, e: e}
	if ra, ok := r.(io.ReaderAt); ok {
		return &folderFileAt{folderFile: file, ReaderAt: ra}, nil
	}
	return &file, nil
}

func (f *folderFS) ReadDir(name string) ([]fs.DirEntry, error) {
	e, err := f.entry("readdir", name)
	if err != nil {
		return nil, err
	}
	if !e.Dir {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: errNotDir}
	}
	entries, err := f.list(name, e)
	if err != nil {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: err}
	}
	return dirEntries(entries), nil
}

func (f *folderFS) Stat(name string) (fs.FileInfo, error) {
	e, err := f.entry("stat", name)
	if err != nil {
		return nil, err
	}
	return folderInfo{e}, nil
}

func (f *folderFS) MediaURI(name string) (string, error) {
	e, err := f.entry("mediauri", name)
	if err != nil {
		return "", err
	}
	if e.Dir {
		return "", &fs.PathError{Op: "mediauri", Path: name, Err: errors.New("is a directory")}
	}
	ms, ok := f.src.(FolderMediaSource)
	if !ok {
		return "", &fs.PathError{Op: "mediauri", Path: name, Err: ErrNoMediaURI}
	}
	uri, err := ms.MediaURI(name, e)
	if err != nil {
		return "", &fs.PathError{Op: "mediauri", Path: name, Err: err}
	}
	return uri, nil
}

var errNotDir = errors.New("not a directory")

// entry finds what name is, listing the folders on its way that were
// not listed yet.
func (f *folderFS) entry(op, name string) (FolderEntry, error) {
	if !fs.ValidPath(name) {
		return FolderEntry{}, &fs.PathError{Op: op, Path: name, Err: fs.ErrInvalid}
	}
	e := f.root
	dir := "."
	for part := range strings.SplitSeq(name, "/") {
		if part == "." {
			break // only "." itself
		}
		if !e.Dir {
			return FolderEntry{}, &fs.PathError{Op: op, Path: name, Err: fs.ErrNotExist}
		}
		f.mu.Lock()
		entries, ok := f.listed[dir]
		f.mu.Unlock()
		if !ok {
			var err error
			if entries, err = f.list(dir, e); err != nil {
				return FolderEntry{}, &fs.PathError{Op: op, Path: name, Err: err}
			}
		}
		i, found := slices.BinarySearchFunc(entries, part, func(e FolderEntry, name string) int { return strings.Compare(e.Name, name) })
		if !found {
			return FolderEntry{}, &fs.PathError{Op: op, Path: name, Err: fs.ErrNotExist}
		}
		e, dir = entries[i], path.Join(dir, part)
	}
	return e, nil
}

// list lists the folder e at name afresh, sorted by name, without the
// names fs.FS cannot open.
func (f *folderFS) list(name string, e FolderEntry) ([]FolderEntry, error) {
	entries, err := f.src.List(name, e)
	if err != nil {
		return nil, err
	}
	entries = slices.DeleteFunc(slices.Clone(entries), func(e FolderEntry) bool {
		return e.Name == "" || e.Name == "." || e.Name == ".." || strings.ContainsRune(e.Name, '/')
	})
	slices.SortStableFunc(entries, func(a, b FolderEntry) int { return strings.Compare(a.Name, b.Name) })
	entries = slices.CompactFunc(entries, func(a, b FolderEntry) bool { return a.Name == b.Name })
	f.mu.Lock()
	f.listed[name] = entries
	f.mu.Unlock()
	return entries, nil
}

// forget drops the listings of the folder at name and of the folders inside it, which a write changed.
func (f *folderFS) forget(name string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for dir := range f.listed {
		if dir == name || name == "." || strings.HasPrefix(dir, name+"/") {
			delete(f.listed, dir)
		}
	}
}

// child finds the entry named base in the folder at dir, listing it afresh, as a write must see what is there now; the folder's own entry comes first.
func (f *folderFS) child(op, dir, base string) (parent FolderEntry, e FolderEntry, found bool, err error) {
	name := path.Join(dir, base)
	parent, err = f.entry(op, dir)
	if err != nil {
		return parent, e, false, &fs.PathError{Op: op, Path: name, Err: underlying(err)}
	}
	if !parent.Dir {
		return parent, e, false, &fs.PathError{Op: op, Path: name, Err: errNotDir}
	}
	entries, err := f.list(dir, parent)
	if err != nil {
		return parent, e, false, &fs.PathError{Op: op, Path: name, Err: err}
	}
	i, found := slices.BinarySearchFunc(entries, base, func(e FolderEntry, name string) int { return strings.Compare(e.Name, name) })
	if found {
		e = entries[i]
	}
	return parent, e, found, nil
}

func underlying(err error) error {
	if pe, ok := err.(*fs.PathError); ok {
		return pe.Err
	}
	return err
}

// writableFolderFS is a FolderFS whose source writes.
type writableFolderFS struct {
	*folderFS
	w FolderWriteSource
}

var _ FolderWriter = (*writableFolderFS)(nil)

var (
	errIsDir    = errors.New("is a directory")
	errNotEmpty = errors.New("directory not empty")
	// errAcrossFolders is what renaming into another folder fails with, as a document tree renames a document only where it is.
	errAcrossFolders = fmt.Errorf("renaming into another folder: %w", errors.ErrUnsupported)
)

// renamed checks that the platform gave e the name it was asked for, as a document provider may change one it cannot store or that clashes; undo, which takes e, puts things back when it did not.
func renamed(op, name, want string, e FolderEntry, undo func(FolderEntry)) error {
	if e.Name == want {
		return nil
	}
	if undo != nil {
		undo(e)
	}
	return &fs.PathError{Op: op, Path: name, Err: fmt.Errorf("the folder named it %q: %w", e.Name, fs.ErrInvalid)}
}

func (f *writableFolderFS) Create(name string) (io.WriteCloser, error) {
	dir, base := path.Split(name)
	dir = path.Clean(dir)
	parent, e, found, err := f.child("create", dir, base)
	if err != nil {
		return nil, err
	}
	if found && e.Dir {
		return nil, &fs.PathError{Op: "create", Path: name, Err: errIsDir}
	}
	if !found {
		e, err = f.w.Create(parent, base)
		f.forget(dir)
		if err != nil {
			return nil, &fs.PathError{Op: "create", Path: name, Err: err}
		}
		if err := renamed("create", name, base, e, func(e FolderEntry) { f.w.Remove(e) }); err != nil {
			return nil, err
		}
	}
	w, err := f.w.OpenWriter(e)
	if err != nil {
		return nil, &fs.PathError{Op: "create", Path: name, Err: err}
	}
	return &folderWriteCloser{WriteCloser: w, onClose: func() { f.forget(dir) }}, nil
}

// folderWriteCloser invalidates a folder's cached listing once a write stream
// closes so subsequent Stat and ReadDir calls observe the updated size and time.
type folderWriteCloser struct {
	io.WriteCloser
	once    sync.Once
	onClose func()
}

func (w *folderWriteCloser) Close() error {
	err := w.WriteCloser.Close()
	w.once.Do(w.onClose)
	return err
}

func (f *writableFolderFS) Mkdir(name string) error {
	dir, base := path.Split(name)
	dir = path.Clean(dir)
	parent, _, found, err := f.child("mkdir", dir, base)
	if err != nil {
		return err
	}
	if found {
		return &fs.PathError{Op: "mkdir", Path: name, Err: fs.ErrExist}
	}
	e, err := f.w.Mkdir(parent, base)
	f.forget(dir)
	if err != nil {
		return &fs.PathError{Op: "mkdir", Path: name, Err: err}
	}
	return renamed("mkdir", name, base, e, func(e FolderEntry) { f.w.Remove(e) })
}

func (f *writableFolderFS) Rename(oldname, newname string) error {
	dir, oldbase := path.Split(oldname)
	dir = path.Clean(dir)
	newdir, newbase := path.Split(newname)
	newdir = path.Clean(newdir)
	mover, canMove := f.w.(FolderMoveSource)
	if newdir != dir && !canMove {
		return &fs.PathError{Op: "rename", Path: oldname, Err: errAcrossFolders}
	}
	oldParent, e, found, err := f.child("rename", dir, oldbase)
	if err != nil {
		return err
	}
	if !found {
		return &fs.PathError{Op: "rename", Path: oldname, Err: fs.ErrNotExist}
	}
	if newdir == dir && oldbase == newbase {
		return nil
	}
	if e.Dir && (newdir == oldname || strings.HasPrefix(newdir, oldname+"/")) {
		return &fs.PathError{Op: "rename", Path: oldname, Err: fs.ErrInvalid}
	}
	newParent, target, found, err := f.child("rename", newdir, newbase)
	if err != nil {
		return err
	}
	if found && (target.Dir || e.Dir) {
		return &fs.PathError{Op: "rename", Path: newname, Err: fs.ErrExist}
	}
	var ne FolderEntry
	if canMove {
		ne, err = mover.Move(e, newParent, newbase)
		f.forget(dir)
		if newdir != dir {
			f.forget(newdir)
		}
		if e.Dir {
			f.forget(oldname)
			f.forget(newname)
		}
		if err != nil {
			return &fs.PathError{Op: "rename", Path: oldname, Err: err}
		}
		return renamed("rename", newname, newbase, ne, func(ne FolderEntry) { mover.Move(ne, oldParent, oldbase) })
	}
	if found {
		// A document provider never replaces: it would name the document "name (1)". Remove the file in the way first, as os.Rename replaces it.
		err := f.w.Remove(target)
		f.forget(dir)
		if err != nil {
			return &fs.PathError{Op: "rename", Path: newname, Err: err}
		}
	}
	ne, err = f.w.Rename(e, newbase)
	f.forget(dir)
	if e.Dir {
		f.forget(oldname)
	}
	if err != nil {
		return &fs.PathError{Op: "rename", Path: oldname, Err: err}
	}
	return renamed("rename", newname, newbase, ne, func(ne FolderEntry) { f.w.Rename(ne, oldbase) })
}

func (f *writableFolderFS) Remove(name string) error {
	dir, base := path.Split(name)
	dir = path.Clean(dir)
	_, e, found, err := f.child("remove", dir, base)
	if err != nil {
		return err
	}
	if !found {
		return &fs.PathError{Op: "remove", Path: name, Err: fs.ErrNotExist}
	}
	if e.Dir {
		// A document provider deletes a folder with what it holds; os.Remove removes only an empty one.
		entries, err := f.list(name, e)
		if err != nil {
			return &fs.PathError{Op: "remove", Path: name, Err: err}
		}
		if len(entries) > 0 {
			return &fs.PathError{Op: "remove", Path: name, Err: errNotEmpty}
		}
	}
	err = f.w.Remove(e)
	f.forget(dir)
	if e.Dir {
		f.forget(name)
	}
	if err != nil {
		return &fs.PathError{Op: "remove", Path: name, Err: err}
	}
	return nil
}

func dirEntries(entries []FolderEntry) []fs.DirEntry {
	out := make([]fs.DirEntry, len(entries))
	for i, e := range entries {
		out[i] = fs.FileInfoToDirEntry(folderInfo{e})
	}
	return out
}

// folderInfo describes an entry; the folder itself is named ".".
type folderInfo struct{ e FolderEntry }

func (i folderInfo) Name() string       { return i.e.Name }
func (i folderInfo) ModTime() time.Time { return i.e.Modified }
func (i folderInfo) IsDir() bool        { return i.e.Dir }
func (i folderInfo) Sys() any           { return nil }

// Size is the file's length, -1 when the platform does not know it: fs.ReadFile takes -1 for an unknown length and panics on less, and net/http's ContentLength means the same by it. A folder's is never unknown, as it holds no bytes.
func (i folderInfo) Size() int64 {
	if i.e.Dir {
		return max(i.e.Size, 0)
	}
	return max(i.e.Size, -1)
}

func (i folderInfo) Mode() fs.FileMode {
	if i.e.Dir {
		return fs.ModeDir | 0o555
	}
	return 0o444
}

type folderFile struct {
	io.ReadSeekCloser
	e FolderEntry
}

func (f *folderFile) Stat() (fs.FileInfo, error) { return folderInfo{f.e}, nil }

type folderFileAt struct {
	folderFile
	io.ReaderAt
}

type folderDir struct {
	fs   *folderFS
	name string
	e    FolderEntry
	// entries are what ReadDir has yet to return, listed on its first
	// call.
	entries []fs.DirEntry
	listed  bool
}

func (d *folderDir) Stat() (fs.FileInfo, error) { return folderInfo{d.e}, nil }
func (d *folderDir) Close() error               { return nil }

func (d *folderDir) Read([]byte) (int, error) {
	return 0, &fs.PathError{Op: "read", Path: d.name, Err: errors.New("is a directory")}
}

func (d *folderDir) ReadDir(n int) ([]fs.DirEntry, error) {
	if !d.listed {
		entries, err := d.fs.list(d.name, d.e)
		if err != nil {
			return nil, &fs.PathError{Op: "readdir", Path: d.name, Err: err}
		}
		d.entries, d.listed = dirEntries(entries), true
	}
	if n <= 0 {
		out := d.entries
		d.entries = nil
		return out, nil
	}
	if len(d.entries) == 0 {
		return nil, io.EOF
	}
	n = min(n, len(d.entries))
	out := d.entries[:n:n]
	d.entries = d.entries[n:]
	return out, nil
}

// TreeFile is a file of a folder the platform lists whole, as the web's
// <input webkitdirectory> does: its path, slash-separated inside the
// folder, and how it opens.
type TreeFile struct {
	Path     string
	Size     int64
	Modified time.Time
	Open     func() (io.ReadSeekCloser, error)
}

// TreeFS is the folder holding files, and the folders their paths name.
func TreeFS(files []TreeFile) fs.FS {
	t := treeSource{}
	seen := map[string]bool{".": true}
	for i, f := range files {
		p := path.Clean(strings.TrimPrefix(f.Path, "/"))
		if !fs.ValidPath(p) || p == "." || seen[p] {
			continue
		}
		seen[p] = true
		dir, name := path.Split(p)
		dir = path.Clean(dir)
		t[dir] = append(t[dir], FolderEntry{Name: name, Size: f.Size, Modified: f.Modified, Handle: files[i].Open})
		// The folders it is in, each once.
		for dir != "." && !seen[dir] {
			seen[dir] = true
			parent, name := path.Split(dir)
			parent = path.Clean(parent)
			t[parent] = append(t[parent], FolderEntry{Name: name, Dir: true})
			dir = parent
		}
	}
	return FolderFS(t, FolderEntry{})
}

// treeSource is what a TreeFS holds, by folder.
type treeSource map[string][]FolderEntry

func (t treeSource) List(name string, _ FolderEntry) ([]FolderEntry, error) { return t[name], nil }

func (treeSource) Open(_ string, e FolderEntry) (io.ReadSeekCloser, error) {
	open, _ := e.Handle.(func() (io.ReadSeekCloser, error))
	if open == nil {
		return nil, fs.ErrNotExist
	}
	return open()
}
