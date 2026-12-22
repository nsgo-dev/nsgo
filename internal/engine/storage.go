package engine

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/filelock"
	"github.com/nsgo-dev/nsgo/internal/logging"
)

// AppDirs returns app id's data, cache and logs directories on this system: Application Support, Caches and, on macOS, Logs in Library on Apple platforms, %APPDATA%, %LOCALAPPDATA% and its Logs on Windows, XDG_DATA_HOME, XDG_CACHE_HOME and XDG_STATE_HOME on Linux, each ignored where it is relative, as the XDG Base Directory specification has it, each with a directory named by id, or "default" when id names no directory. Android's runtime supplies the app's data and cache directories. On iOS, watchOS and Android, logs go in the data directory. All are "" on the web.
func AppDirs(id string) (data, cache, logs string) {
	return appDirs(runtime.GOOS, id, os.Getenv)
}

// AppGroupDirs returns an iOS app's directories with persistent data and
// logs in the App Group container shared with its App Clip. The cache
// stays in the bundle's sandbox, so purging it cannot discard shared data.
func AppGroupDirs(id, container string) (data, cache, logs string) {
	_, cache, _ = AppDirs(id)
	data = filepath.Join(container, "Library", "Application Support", "NSGo")
	return data, cache, filepath.Join(data, "logs")
}

func appDirs(goos, id string, env func(string) string) (data, cache, logs string) {
	home := env("HOME")
	under := func(dir, rest string) string {
		if dir == "" {
			return ""
		}
		return filepath.Join(dir, rest)
	}
	switch goos {
	case "android":
		data, cache = env("NSGO_DATA_DIR"), env("NSGO_CACHE_DIR")
		return data, cache, under(data, "logs")
	case "js":
		return "", "", ""
	case "darwin", "ios":
		data, cache = under(home, "Library/Application Support"), under(home, "Library/Caches")
		if goos == "darwin" {
			logs = under(home, "Library/Logs")
		}
	case "windows":
		data, cache = env("APPDATA"), env("LOCALAPPDATA")
	default:
		// The XDG Base Directory specification has a relative path, which would follow the directory the app starts in, ignored, as is a relative HOME.
		home = absolutePOSIX(home)
		data, cache, logs = absolutePOSIX(env("XDG_DATA_HOME")), absolutePOSIX(env("XDG_CACHE_HOME")), absolutePOSIX(env("XDG_STATE_HOME"))
		if data == "" {
			data = under(home, ".local/share")
		}
		if cache == "" {
			cache = under(home, ".cache")
		}
		if logs == "" {
			logs = under(home, ".local/state")
		}
	}
	name := appDirName(id)
	data, cache, logs = under(data, name), under(cache, name), under(logs, name)
	switch goos {
	case "windows":
		// Local, not roaming: logs stay on the machine that wrote them.
		logs = under(cache, "Logs")
	case "ios":
		// Not under Caches, which the system purges.
		logs = under(data, "logs")
	}
	return data, cache, logs
}

// absolutePOSIX is path, or "" where it is not an absolute POSIX path.
// Using POSIX rules rather than filepath.IsAbs keeps appDirs("linux", ...)
// independent of the host OS when tested on Windows.
func absolutePOSIX(path string) string {
	if !strings.HasPrefix(path, "/") {
		return ""
	}
	return path
}

// appDirName is the directory of app id: the id, or "default" for an id
// that is empty or would leave the directory it is joined to. A colon is
// refused as in a package's app id: on Windows filepath.Join with "C:x"
// addresses a drive-relative path and "name:stream" an NTFS alternate
// data stream.
func appDirName(id string) string {
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, "/\\:\x00") {
		return "default"
	}
	return id
}

// NewStorage returns a store kept by backend, for platforms that keep the
// app's entries themselves, such as in the browser's localStorage.
func NewStorage(backend driver.StorageBackend) *core.Store {
	return NewStorageWithQuota(backend, 0)
}

// NewStorageWithQuota is NewStorage with an app quota in bytes.
func NewStorageWithQuota(backend driver.StorageBackend, quota int) *core.Store {
	if backend == nil {
		return core.NewStoreWithQuota(nil, quota)
	}
	return core.NewStoreWithQuota(storageBackend{backend}, quota)
}

// storageBackend adapts the platform's private persistence messages to the
// host-facing contract core owns.
type storageBackend struct {
	driver.StorageBackend
}

func (b storageBackend) Write(c core.StorageChange) {
	_ = b.WriteErr(c)
}

func (b storageBackend) WriteErr(c core.StorageChange) error {
	var op driver.StorageOp
	switch c.Op {
	case core.StorageSet:
		op = driver.StorageSet
	case core.StorageRemove:
		op = driver.StorageRemove
	case core.StorageClear:
		op = driver.StorageClear
	default:
		return nil
	}
	change := driver.StorageChange{Op: op, Key: c.Key, Value: c.Value}
	if checked, ok := b.StorageBackend.(driver.StorageBackendWithErrors); ok {
		return checked.WriteErr(change)
	}
	b.StorageBackend.Write(change)
	return nil
}

// OpenFileStorage returns the store kept in dir/storage.json and the
// storage.log beside it: the one already open in this process, so every
// engine of the app shares it, or a new one. The directory is made on the
// first write.
func OpenFileStorage(dir string) *core.Store {
	path := filepath.Join(dir, "storage.json")
	openMu.Lock()
	defer openMu.Unlock()
	if s := open[path]; s != nil {
		return s
	}
	f := &fileStorage{path: path}
	s := NewStorage(f)
	open[path] = s
	files = append(files, f)
	return s
}

var (
	openMu sync.Mutex
	open   = map[string]*core.Store{}
	files  []*fileStorage
)

// SyncStorage waits until every change made so far to the stores
// OpenFileStorage returned is written, then folds each one's log into its
// storage.json, so an app that stopped cleanly leaves one plain file.
// Platforms call it as the process ends, which would otherwise cut an
// in-flight write short.
func SyncStorage() {
	openMu.Lock()
	all := slices.Clone(files)
	openMu.Unlock()
	for _, f := range all {
		if err := f.compact(); err != nil {
			logging.Errorf("nsgo: the app's storage could not be compacted: %v", err)
		}
	}
}

// logMin is how many bytes of changes the log takes before storage.json is
// rewritten, however small that file is.
const logMin = 64 << 10

// fileStorage keeps the entries in storage.json, a JSON object, and the
// changes since it was last written in storage.log beside it, one JSON line
// each: ["set", key, value], ["remove", key] or ["clear"]. A change is
// appended to the log, and storage.json is rewritten, and the log removed,
// only once the log would grow past it and past logMin, so a change costs
// about twice its own bytes however much the other entries hold.
//
// Every read and write holds a cross-process advisory lock on
// storage.json.lock, and a write appends only its own change, so processes
// changing disjoint keys keep each other's changes. Replaying a log over
// the storage.json written from it gives the same entries, so a crash
// between writing that file and removing the log loses nothing, and a
// crash in an append loses only that change: a read replays the log up to
// its first line that is not a whole change, and the next append cuts the
// rest off.
type fileStorage struct {
	path string
	mu   sync.Mutex
	// log is storage.log as this process last read or wrote it, nil when
	// unknown, and logLen the bytes of its whole changes then.
	log    fs.FileInfo
	logLen int64
}

var _ driver.StorageBackendWithErrors = (*fileStorage)(nil)

func (f *fileStorage) lockPath() string {
	return f.path + ".lock"
}

func (f *fileStorage) logPath() string {
	return strings.TrimSuffix(f.path, ".json") + ".log"
}

func (f *fileStorage) Load() (map[string]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var entries map[string]string
	err := filelock.WithLockIfWritable(f.lockPath(), func() error {
		var rerr error
		entries, rerr = f.readLocked()
		return rerr
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

// readLocked returns storage.json's entries with the log's changes applied
// while the caller holds any cross-process lock, nil when neither file
// exists. A storage.json that reads but does not parse is set aside as
// storage.json.corrupt, with its log as storage.log.corrupt, rather than
// left for the next write to replace. Only a successfully quarantined file
// can start an empty store.
func (f *fileStorage) readLocked() (map[string]string, error) {
	f.log = nil
	var entries map[string]string
	data, err := os.ReadFile(f.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		if entries, err = decodeStringMap(data); err != nil {
			return nil, f.setAside(err)
		}
	}
	file, err := os.Open(f.logPath())
	if errors.Is(err, fs.ErrNotExist) {
		return entries, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	log, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	if entries == nil {
		entries = map[string]string{}
	}
	f.log, f.logLen = info, replayLog(entries, log)
	return entries, nil
}

// setAside moves a storage.json that does not parse, and its log, out of
// the way, reporting an error only when they could not be moved.
func (f *fileStorage) setAside(parseErr error) error {
	aside := f.path + ".corrupt"
	// The log first: its changes were made to the entries set aside, and
	// one left without them would replay over none.
	err := filelock.ReplaceFile(f.logPath(), f.logPath()+".corrupt")
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	if err == nil {
		err = filelock.ReplaceFile(f.path, aside)
	}
	if err != nil {
		return fmt.Errorf("%s: %w; it could not be set aside (%v)", f.path, parseErr, err)
	}
	_ = filelock.SyncDir(filepath.Dir(f.path))
	logging.Errorf("nsgo: the app's storage could not be parsed: %v; it was set aside as %s", parseErr, aside)
	return nil
}

func (f *fileStorage) Write(c driver.StorageChange) {
	if err := f.WriteErr(c); err != nil {
		logging.Errorf("nsgo: the app's storage could not be written: %v", err)
	}
}

// WriteErr keeps c under the cross-process lock: appended to the log, or,
// once the log has outgrown storage.json, in storage.json rewritten from
// the latest entries on disk.
func (f *fileStorage) WriteErr(c driver.StorageChange) error {
	if c.Op > driver.StorageClear {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	dir := filepath.Dir(f.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	filelock.TightenDir(dir)

	return filelock.WithLock(f.lockPath(), func() error {
		line := appendChange(nil, c)
		logLen, err := f.logLength()
		if err != nil {
			return err
		}
		var snapshot int64
		info, err := os.Stat(f.path)
		exists := err == nil
		switch {
		case exists:
			snapshot = info.Size()
			filelock.TightenFile(f.path)
		case !errors.Is(err, fs.ErrNotExist):
			return err
		}
		// The first change makes storage.json, which costs no more than a
		// log of it.
		if exists && logLen+int64(len(line)) <= max(snapshot, logMin) {
			return f.appendLocked(line, logLen)
		}
		entries, err := f.readLocked()
		if err != nil {
			return err
		}
		if entries == nil {
			entries = map[string]string{}
		}
		if f.log != nil {
			// The log is folded in before the change is kept: a log left
			// beside a file holding a later change would undo it.
			if snapshot, err = f.rewriteLocked(entries); err != nil {
				return err
			}
			if int64(len(line)) <= max(snapshot, logMin) {
				return f.appendLocked(line, 0)
			}
		}
		applyChange(entries, c)
		_, err = f.rewriteLocked(entries)
		return err
	})
}

// logLength returns the bytes of the log's whole changes, reading it again
// only when another process may have changed it since this one last did.
// The caller holds the lock.
func (f *fileStorage) logLength() (int64, error) {
	info, err := os.Stat(f.logPath())
	if errors.Is(err, fs.ErrNotExist) {
		f.log = nil
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if f.log != nil && os.SameFile(f.log, info) && info.Size() == f.logLen && info.ModTime().Equal(f.log.ModTime()) {
		return f.logLen, nil
	}
	log, err := os.ReadFile(f.logPath())
	if err != nil {
		return 0, err
	}
	return replayLog(nil, log), nil
}

// appendLocked writes line to the log at offset at, the end of its whole
// changes, cutting off what follows them. The caller holds the lock.
func (f *fileStorage) appendLocked(line []byte, at int64) (err error) {
	f.log = nil
	file, err := os.OpenFile(f.logPath(), os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			// What part of the line was written is cut off again.
			_ = file.Truncate(at)
		}
		if cerr := file.Close(); err == nil {
			err = cerr
		}
	}()
	if err := filelock.ChmodFile(file, 0o600); err != nil {
		return err
	}
	if err := file.Truncate(at); err != nil {
		return err
	}
	if _, err := file.WriteAt(line, at); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if at == 0 {
		// The log just made lasts a power loss with the change in it.
		if err := filelock.SyncDir(filepath.Dir(f.path)); err != nil {
			return err
		}
	}
	info, err := file.Stat()
	if err != nil {
		return err
	}
	f.log, f.logLen = info, at+int64(len(line))
	return nil
}

// rewriteLocked writes entries to storage.json and removes the log,
// returning the file's bytes. The caller holds the lock.
func (f *fileStorage) rewriteLocked(entries map[string]string) (int64, error) {
	data := encodeStringMap(entries)
	if err := writeFile(f.path, data); err != nil {
		return 0, err
	}
	f.log = nil
	if err := os.Remove(f.logPath()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return 0, err
	}
	return int64(len(data)), nil
}

// compact folds the log, if any, into storage.json.
func (f *fileStorage) compact() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, err := os.Lstat(f.logPath()); err != nil {
		return nil
	}
	return filelock.WithLock(f.lockPath(), func() error {
		entries, err := f.readLocked()
		if err != nil || f.log == nil {
			return err
		}
		_, err = f.rewriteLocked(entries)
		return err
	})
}

func writeFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	file, err := os.CreateTemp(dir, ".storage-*.tmp")
	if err != nil {
		return err
	}
	tmp := file.Name()
	keep := false
	defer func() {
		if !keep {
			_ = os.Remove(tmp)
		}
	}()
	if err := filelock.ChmodFile(file, 0o600); err != nil {
		_ = file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := filelock.ReplaceFile(tmp, path); err != nil {
		return err
	}
	keep = true
	return filelock.SyncDir(dir)
}

// SetDirs sets the app's directories and keeps its storage in a file in
// data, unless data is "". Its configuration directory is data until the
// platform sets ConfigDir (AppConfigDir).
func (o *Options) SetDirs(data, cache, logs string) {
	o.DataDir, o.CacheDir, o.LogsDir, o.ConfigDir = data, cache, logs, data
	if data != "" {
		o.Storage = OpenFileStorage(data)
	}
}

// AppConfigDir returns app id's configuration directory: XDG_CONFIG_HOME, else ~/.config, with a directory named by id on Linux and other XDG systems, ignoring a relative path as AppDirs does, and data, the app's data directory, on the platforms that keep no configuration apart from data, macOS, iOS, Windows, Android and the web among them.
func AppConfigDir(id, data string) string {
	return appConfigDir(runtime.GOOS, id, data, os.Getenv)
}

func appConfigDir(goos, id, data string, env func(string) string) string {
	switch goos {
	case "android", "js", "darwin", "ios", "windows", "wasip1":
		return data
	}
	config := absolutePOSIX(env("XDG_CONFIG_HOME"))
	if config == "" {
		home := absolutePOSIX(env("HOME"))
		if home == "" {
			return ""
		}
		config = filepath.Join(home, ".config")
	}
	return filepath.Join(config, appDirName(id))
}
