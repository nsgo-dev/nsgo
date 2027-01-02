package driver

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

// writeThrough runs what an app receiving a folder does: create a .part file, write it, rename it once complete, then list and read the result; it removes a second file and an empty folder on the way.
func writeThrough(t *testing.T, d Directory) {
	t.Helper()
	if err := d.Mkdir("incoming"); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := d.Mkdir("incoming"); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("Mkdir of an existing folder = %v, want ErrExist", err)
	}
	w, err := d.Create("incoming/a.part")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := io.WriteString(w, "hello, "); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, "world"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Create truncates a file that is there.
	w, err = d.Create("incoming/old")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(w, "a longer stale file")
	w.Close()
	w, err = d.Create("incoming/old")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(w, "short")
	w.Close()
	if got, err := fs.ReadFile(d, "incoming/old"); err != nil || string(got) != "short" {
		t.Fatalf("a truncated file reads %q, %v", got, err)
	}
	if info, err := d.Stat("incoming/old"); err != nil || info.Size() != int64(len("short")) {
		t.Fatalf("Stat of a truncated file = %d, %v, want %d", info.Size(), err, len("short"))
	}
	// Rename replaces a file in the way.
	w, err = d.Create("incoming/a")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(w, "a stale copy")
	w.Close()
	if err := d.Rename("incoming/a.part", "incoming/a"); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	if got, err := fs.ReadFile(d, "incoming/a"); err != nil || string(got) != "hello, world" {
		t.Fatalf("the renamed file reads %q, %v", got, err)
	}
	if _, err := d.Stat("incoming/a.part"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the old name: %v, want ErrNotExist", err)
	}
	if err := d.Remove("incoming/old"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := d.Remove("incoming/old"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Remove of a removed file = %v, want ErrNotExist", err)
	}
	if err := d.Remove("incoming"); err == nil {
		t.Fatal("Remove removed a folder that holds a file")
	}
	if err := d.Mkdir("incoming/empty"); err != nil {
		t.Fatal(err)
	}
	if err := d.Remove("incoming/empty"); err != nil {
		t.Fatalf("Remove of an empty folder: %v", err)
	}
	entries, err := d.ReadDir("incoming")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{"a"}) {
		t.Fatalf("the folder holds %q, want [a]", names)
	}
	for _, name := range []string{"", ".", "../x", "/abs", "a/../b"} {
		if _, err := d.Create(name); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("Create(%q) = %v, want ErrInvalid", name, err)
		}
	}
}

func TestDirectoryWritesThroughPath(t *testing.T) {
	dir := t.TempDir()
	d := FinishDirectory(Directory{Path: dir}, true)
	if !d.Writable {
		t.Fatal("a folder on disk picked for writing is not Writable")
	}
	writeThrough(t, d)
	if got, err := os.ReadFile(filepath.Join(dir, "incoming", "a")); err != nil || string(got) != "hello, world" {
		t.Fatalf("the file on disk reads %q, %v", got, err)
	}
	// A link out of the folder writes nowhere outside it.
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "out")); err == nil {
		if _, err := d.Create("out/escaped"); err == nil {
			t.Error("Create followed a link out of the folder")
		}
		if _, err := os.Stat(filepath.Join(outside, "escaped")); err == nil {
			t.Error("a file was written outside the folder")
		}
	}
}

func TestDirectoryWriteNeedsWrite(t *testing.T) {
	dir := t.TempDir()
	d := FinishDirectory(Directory{Path: dir}, false)
	if d.Writable {
		t.Fatal("a folder picked without Write is Writable")
	}
	if _, err := d.Create("a"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Create in a folder picked without Write = %v, want ErrPermission", err)
	}
	if err := d.Mkdir("a"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Mkdir = %v, want ErrPermission", err)
	}
	if err := d.Rename("a", "b"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Rename = %v, want ErrPermission", err)
	}
	if err := d.Remove("a"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Remove = %v, want ErrPermission", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("the folder holds %d entries after refused writes", len(entries))
	}
	// A folder the platform reads but cannot write, as the web's, says so even when the app asked.
	web := FinishDirectory(Directory{FS: fstest.MapFS{}}, true)
	if web.Writable {
		t.Fatal("a folder that cannot be written is Writable")
	}
	if _, err := web.Create("a"); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("Create in a folder that cannot be written = %v, want ErrUnsupported", err)
	}
	if err := (Directory{}).Mkdir("a"); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("Mkdir in an empty Directory = %v, want ErrUnsupported", err)
	}
	// A pathless folder whose grant reads only.
	src := newProvider()
	readOnly := FinishDirectory(Directory{FS: FolderFS(src, FolderEntry{Handle: "root"})}, true)
	if _, err := readOnly.Create("a"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Create in a folder whose grant reads only = %v, want ErrPermission", err)
	}
}

func TestDirectoryTokens(t *testing.T) {
	for _, c := range []struct {
		d     Directory
		write bool
		token string
	}{
		{Directory{Path: "/m", Token: "/m"}, true, "rw:/m"},
		{Directory{Path: "/m", Token: "/m"}, false, "/m"},
		{Directory{Path: "/m"}, true, ""},
		{Directory{FS: fstest.MapFS{}, Token: "content://t", Writable: true}, true, "rw:content://t"},
		{Directory{FS: fstest.MapFS{}, Token: "content://t", Writable: true}, false, "content://t"},
		{Directory{FS: fstest.MapFS{}, Token: "content://t"}, true, "content://t"},
	} {
		got := FinishDirectory(c.d, c.write)
		if got.Token != c.token {
			t.Errorf("FinishDirectory(%+v, %v).Token = %q, want %q", c.d, c.write, got.Token, c.token)
		}
		raw, write := ParseDirectoryToken(got.Token)
		if want := got.Writable && c.d.Token != ""; raw != c.d.Token || write != want {
			t.Errorf("ParseDirectoryToken(%q) = %q, %v; want %q, %v", got.Token, raw, write, c.d.Token, want)
		}
	}
}

// provider is a FolderWriteSource over memory that behaves as Android's document providers do: IDs are paths, a clashing name gets " (1)", and deleting a folder deletes what it holds.
type provider struct {
	mu    sync.Mutex
	docs  map[string][]byte // files by ID
	dirs  map[string]bool   // folders by ID
	names map[string]string // forced names by requested name
}

func newProvider() *provider {
	return &provider{docs: map[string][]byte{}, dirs: map[string]bool{"root": true}, names: map[string]string{}}
}

func (p *provider) List(_ string, e FolderEntry) ([]FolderEntry, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	dir := e.Handle.(string)
	var out []FolderEntry
	add := func(id string, isDir bool) {
		if name, ok := strings.CutPrefix(id, dir+"/"); ok && !strings.Contains(name, "/") {
			out = append(out, FolderEntry{Name: name, Dir: isDir, Size: int64(len(p.docs[id])), Handle: id})
		}
	}
	for id := range p.docs {
		add(id, false)
	}
	for id := range p.dirs {
		add(id, true)
	}
	return out, nil
}

func (p *provider) Open(_ string, e FolderEntry) (io.ReadSeekCloser, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return bytesFile{bytes.NewReader(p.docs[e.Handle.(string)])}, nil
}

// unique is name in dir, or "name (n)" when it is taken.
func (p *provider) unique(dir, name string) string {
	if forced, ok := p.names[name]; ok {
		name = forced
	}
	base := name
	for n := 1; ; n++ {
		id := dir + "/" + name
		if _, ok := p.docs[id]; !ok && !p.dirs[id] {
			return name
		}
		name = fmt.Sprintf("%s (%d)", base, n)
	}
}

func (p *provider) Create(dir FolderEntry, name string) (FolderEntry, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	name = p.unique(dir.Handle.(string), name)
	id := dir.Handle.(string) + "/" + name
	p.docs[id] = nil
	return FolderEntry{Name: name, Handle: id}, nil
}

func (p *provider) Mkdir(dir FolderEntry, name string) (FolderEntry, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	name = p.unique(dir.Handle.(string), name)
	id := dir.Handle.(string) + "/" + name
	p.dirs[id] = true
	return FolderEntry{Name: name, Dir: true, Handle: id}, nil
}

type providerWriter struct {
	p   *provider
	id  string
	buf bytes.Buffer
}

func (w *providerWriter) Write(b []byte) (int, error) { return w.buf.Write(b) }

func (w *providerWriter) Close() error {
	w.p.mu.Lock()
	defer w.p.mu.Unlock()
	w.p.docs[w.id] = w.buf.Bytes()
	return nil
}

func (p *provider) OpenWriter(e FolderEntry) (io.WriteCloser, error) {
	return &providerWriter{p: p, id: e.Handle.(string)}, nil
}

func (p *provider) Rename(e FolderEntry, name string) (FolderEntry, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	old := e.Handle.(string)
	dir := old[:strings.LastIndexByte(old, '/')]
	name = p.unique(dir, name)
	id := dir + "/" + name
	for k, v := range p.docs {
		if k == old || strings.HasPrefix(k, old+"/") {
			delete(p.docs, k)
			p.docs[id+k[len(old):]] = v
		}
	}
	for k := range p.dirs {
		if k == old || strings.HasPrefix(k, old+"/") {
			delete(p.dirs, k)
			p.dirs[id+k[len(old):]] = true
		}
	}
	e.Name, e.Handle = name, id
	return e, nil
}

func (p *provider) Remove(e FolderEntry) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	id := e.Handle.(string)
	for k := range p.docs {
		if k == id || strings.HasPrefix(k, id+"/") {
			delete(p.docs, k)
		}
	}
	for k := range p.dirs {
		if k == id || strings.HasPrefix(k, id+"/") {
			delete(p.dirs, k)
		}
	}
	return nil
}

func TestFolderFSWrites(t *testing.T) {
	src := newProvider()
	d := FinishDirectory(Directory{FS: FolderFS(src, FolderEntry{Handle: "root"}), Writable: true}, true)
	if !d.Writable {
		t.Fatal("a folder whose grant writes, picked for writing, is not Writable")
	}
	writeThrough(t, d)
	if got := string(src.docs["root/incoming/a"]); got != "hello, world" {
		t.Fatalf("the provider holds %q", got)
	}
	if len(src.docs) != 1 {
		t.Fatalf("the provider holds %v, want only root/incoming/a", src.docs)
	}
	if err := fstest.TestFS(d, "incoming/a"); err != nil {
		t.Fatal(err)
	}

	// A document tree renames only where a document is.
	if err := d.Mkdir("other"); err != nil {
		t.Fatal(err)
	}
	if err := d.Rename("incoming/a", "other/a"); !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("Rename into another folder = %v, want ErrUnsupported", err)
	}

	// A provider that names a document otherwise leaves nothing behind and says so.
	src.names["bad:name"] = "bad_name"
	if _, err := d.Create("bad:name"); !errors.Is(err, fs.ErrInvalid) || !strings.Contains(err.Error(), "bad_name") {
		t.Fatalf("Create named otherwise = %v, want ErrInvalid naming it", err)
	}
	if _, ok := src.docs["root/bad_name"]; ok {
		t.Fatal("a document named otherwise was left in the folder")
	}
	if err := d.Rename("incoming/a", "bad:name"); err == nil {
		t.Fatal("Rename across folders by a bare name succeeded")
	}
	if err := d.Rename("incoming/a", "incoming/bad:name"); !errors.Is(err, fs.ErrInvalid) {
		t.Fatalf("Rename named otherwise = %v, want ErrInvalid", err)
	}
	if _, err := d.Stat("incoming/a"); err != nil {
		t.Fatalf("a rename named otherwise was not undone: %v", err)
	}

	// Renaming a folder forgets the listings under its old name.
	if err := d.Rename("incoming", "done"); err != nil {
		t.Fatal(err)
	}
	if got, err := fs.ReadFile(d, "done/a"); err != nil || string(got) != "hello, world" {
		t.Fatalf("a file in a renamed folder reads %q, %v", got, err)
	}
	if _, err := d.Stat("incoming/a"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("a file under a folder's old name: %v, want ErrNotExist", err)
	}
	if _, err := d.Create("done/a/b"); err == nil {
		t.Fatal("Create inside a file succeeded")
	}
	if _, err := d.Create("done"); err == nil {
		t.Fatal("Create over a folder succeeded")
	}
}

type movingProvider struct {
	*provider
}

func (m *movingProvider) Move(e FolderEntry, dir FolderEntry, name string) (FolderEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	old := e.Handle.(string)
	dst := dir.Handle.(string) + "/" + name
	if !e.Dir {
		delete(m.docs, dst)
	}
	for k, v := range m.docs {
		if k == old || strings.HasPrefix(k, old+"/") {
			delete(m.docs, k)
			m.docs[dst+k[len(old):]] = v
		}
	}
	for k := range m.dirs {
		if k == old || strings.HasPrefix(k, old+"/") {
			delete(m.dirs, k)
			m.dirs[dst+k[len(old):]] = true
		}
	}
	e.Name, e.Handle = name, dst
	return e, nil
}

func TestFolderFSMoveSource(t *testing.T) {
	src := &movingProvider{provider: newProvider()}
	d := FinishDirectory(Directory{FS: FolderFS(src, FolderEntry{Handle: "root"}), Writable: true}, true)
	writeThrough(t, d)
	if err := d.Mkdir("other"); err != nil {
		t.Fatal(err)
	}
	// Cross-folder file move replacing an existing file.
	w, err := d.Create("other/dest")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(w, "stale")
	w.Close()
	if err := d.Rename("incoming/a", "other/dest"); err != nil {
		t.Fatalf("cross-folder Rename: %v", err)
	}
	if got, err := fs.ReadFile(d, "other/dest"); err != nil || string(got) != "hello, world" {
		t.Fatalf("moved file reads %q, %v", got, err)
	}
	if _, err := d.Stat("incoming/a"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("old path after cross-folder move = %v, want ErrNotExist", err)
	}
	// Cannot move a directory into itself.
	if err := d.Rename("other", "other/sub"); !errors.Is(err, fs.ErrInvalid) {
		t.Fatalf("Rename directory into itself = %v, want ErrInvalid", err)
	}
	// Moving a directory into another folder moves its contents and updates listings.
	if err := d.Rename("other", "incoming/moved"); err != nil {
		t.Fatalf("cross-folder directory Rename: %v", err)
	}
	if got, err := fs.ReadFile(d, "incoming/moved/dest"); err != nil || string(got) != "hello, world" {
		t.Fatalf("file in moved directory reads %q, %v", got, err)
	}
	if _, err := d.Stat("other"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("old directory after move = %v, want ErrNotExist", err)
	}
}
