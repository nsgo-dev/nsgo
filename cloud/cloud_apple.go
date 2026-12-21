//go:build darwin

package cloud

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"

	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

var (
	appleOnce sync.Once
	appleLib  uintptr

	selAlloc       objc.SEL
	selInit        objc.SEL
	selRetain      objc.SEL
	selRelease     objc.SEL
	selDrain       objc.SEL
	selCount       objc.SEL
	selObjectAtIdx objc.SEL

	// Foundation notification & metadata key constants.
	kvDidChangeNotification objc.ID
	kvChangeReasonKey       objc.ID
	kvChangedKeysKey        objc.ID
	mdScopeUbiquitousDocs   objc.ID
	mdItemFSNameKey         objc.ID
	mdItemURLKey            objc.ID
	mdDidUpdateNote         objc.ID
	mdDidFinishNote         objc.ID
	mdUpdateAddedKey        objc.ID
	mdUpdateChangedKey      objc.ID
	mdUpdateRemovedKey      objc.ID
)

func initApple() {
	appleOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		appleLib = lib
		selAlloc = ffi.RegisterName("alloc")
		selInit = ffi.RegisterName("init")
		selRetain = ffi.RegisterName("retain")
		selRelease = ffi.RegisterName("release")
		selDrain = ffi.RegisterName("drain")
		selCount = ffi.RegisterName("count")
		selObjectAtIdx = ffi.RegisterName("objectAtIndex:")

		kvDidChangeNotification = foundationConst(lib, "NSUbiquitousKeyValueStoreDidChangeExternallyNotification")
		kvChangeReasonKey = foundationConst(lib, "NSUbiquitousKeyValueStoreChangeReasonKey")
		kvChangedKeysKey = foundationConst(lib, "NSUbiquitousKeyValueStoreChangedKeysKey")
		mdScopeUbiquitousDocs = foundationConst(lib, "NSMetadataQueryUbiquitousDocumentsScope")
		mdItemFSNameKey = foundationConst(lib, "NSMetadataItemFSNameKey")
		mdItemURLKey = foundationConst(lib, "NSMetadataItemURLKey")
		mdDidUpdateNote = foundationConst(lib, "NSMetadataQueryDidUpdateNotification")
		mdDidFinishNote = foundationConst(lib, "NSMetadataQueryDidFinishGatheringNotification")
		mdUpdateAddedKey = foundationConst(lib, "NSMetadataQueryUpdateAddedItemsKey")
		mdUpdateChangedKey = foundationConst(lib, "NSMetadataQueryUpdateChangedItemsKey")
		mdUpdateRemovedKey = foundationConst(lib, "NSMetadataQueryUpdateRemovedItemsKey")
	})
}

func foundationConst(lib uintptr, name string) objc.ID {
	addr, err := purego.Dlsym(lib, name)
	if err != nil || addr == 0 {
		return 0
	}
	return objc.ID(**(**uintptr)(unsafe.Pointer(&addr)))
}

func sel(name string) objc.SEL { return ffi.RegisterName(name) }

func withAutoreleasePool(fn func()) {
	initApple()
	cls := ffi.GetClass("NSAutoreleasePool")
	if cls == 0 {
		fn()
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := ffi.GetID(ffi.GetID(objc.ID(cls), selAlloc), selInit)
	defer ffi.Send(pool, selDrain)
	fn()
}

func newNSString(s string) objc.ID {
	cls := objc.ID(ffi.GetClass("NSString"))
	if len(s) == 0 {
		return ffi.GetID(ffi.GetID(cls, selAlloc), selInit)
	}
	b := []byte(s)
	const nsUTF8StringEncoding = uint(4)
	ns := ffi.GetIDOfPtrUintUint(ffi.GetID(cls, selAlloc), sel("initWithBytes:length:encoding:"), unsafe.Pointer(&b[0]), uint(len(b)), nsUTF8StringEncoding)
	runtime.KeepAlive(b)
	return ns
}

func goString(ns objc.ID) string {
	if ns == 0 {
		return ""
	}
	p := (*byte)(ffi.GetPtr(ns, sel("UTF8String")))
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func newNSData(b []byte) objc.ID {
	cls := objc.ID(ffi.GetClass("NSData"))
	if len(b) == 0 {
		return ffi.GetID(ffi.GetID(cls, selAlloc), selInit)
	}
	d := ffi.GetIDOfPtrUint(ffi.GetID(cls, selAlloc), sel("initWithBytes:length:"), unsafe.Pointer(&b[0]), uint(len(b)))
	runtime.KeepAlive(b)
	return d
}

func goBytes(data objc.ID) []byte {
	if data == 0 {
		return nil
	}
	n := ffi.GetUint(data, sel("length"))
	if n == 0 {
		return []byte{}
	}
	p := (*byte)(ffi.GetPtr(data, sel("bytes")))
	if p == nil {
		return []byte{}
	}
	out := make([]byte, n)
	copy(out, unsafe.Slice(p, n))
	return out
}

func nsDateToTime(date objc.ID) time.Time {
	if date == 0 {
		return time.Time{}
	}
	secs := ffi.GetFloat(date, sel("timeIntervalSince1970"))
	return time.UnixMicro(int64(secs * 1e6)).UTC()
}

func nsError(errID objc.ID) error {
	if errID == 0 {
		return nil
	}
	desc := goString(ffi.GetID(errID, sel("localizedDescription")))
	if desc == "" {
		return errors.New("cloud: Foundation error")
	}
	return fmt.Errorf("cloud: %s", desc)
}

func appleCloudAvailable() bool {
	initApple()
	fmClass := ffi.GetClass("NSFileManager")
	if fmClass == 0 {
		return false
	}
	fm := ffi.GetID(objc.ID(fmClass), sel("defaultManager"))
	if fm == 0 {
		return false
	}
	return ffi.GetID(fm, sel("ubiquityIdentityToken")) != 0
}

func kvDefaultStore() (objc.ID, error) {
	if !appleCloudAvailable() {
		return 0, ErrUnavailable
	}
	cls := ffi.GetClass("NSUbiquitousKeyValueStore")
	if cls == 0 {
		return 0, ErrUnavailable
	}
	store := ffi.GetID(objc.ID(cls), sel("defaultStore"))
	if store == 0 {
		return 0, ErrUnavailable
	}
	return store, nil
}

func platformGet(key string) (val []byte, err error) {
	withAutoreleasePool(func() {
		store, e := kvDefaultStore()
		if e != nil {
			err = e
			return
		}
		k := newNSString(key)
		defer ffi.Send(k, selRelease)
		if data := ffi.GetIDOfID(store, sel("dataForKey:"), k); data != 0 {
			val = goBytes(data)
			return
		}
		if str := ffi.GetIDOfID(store, sel("stringForKey:"), k); str != 0 {
			val = []byte(goString(str))
			return
		}
		obj := ffi.GetIDOfID(store, sel("objectForKey:"), k)
		if obj == 0 {
			err = ErrNotFound
			return
		}
		val = []byte(goString(ffi.GetID(obj, sel("description"))))
	})
	return val, err
}

func platformSet(key string, value []byte) (err error) {
	withAutoreleasePool(func() {
		store, e := kvDefaultStore()
		if e != nil {
			err = e
			return
		}
		k := newNSString(key)
		defer ffi.Send(k, selRelease)
		d := newNSData(value)
		defer ffi.Send(d, selRelease)
		ffi.SendIDID(store, sel("setObject:forKey:"), d, k)
		if !ffi.GetBool(store, sel("synchronize")) {
			err = ErrUnavailable
		}
	})
	return err
}

func platformDelete(key string) (err error) {
	withAutoreleasePool(func() {
		store, e := kvDefaultStore()
		if e != nil {
			err = e
			return
		}
		k := newNSString(key)
		defer ffi.Send(k, selRelease)
		ffi.SendID(store, sel("removeObjectForKey:"), k)
		if !ffi.GetBool(store, sel("synchronize")) {
			err = ErrUnavailable
		}
	})
	return err
}

func platformKeys() (keys []string, err error) {
	withAutoreleasePool(func() {
		store, e := kvDefaultStore()
		if e != nil {
			err = e
			return
		}
		dict := ffi.GetID(store, sel("dictionaryRepresentation"))
		if dict == 0 {
			keys = []string{}
			return
		}
		allKeys := ffi.GetID(dict, sel("allKeys"))
		n := ffi.GetUint(allKeys, selCount)
		keys = make([]string, 0, n)
		for i := range n {
			item := ffi.GetIDOfUint(allKeys, selObjectAtIdx, i)
			keys = append(keys, goString(item))
		}
		slices.Sort(keys)
	})
	return keys, err
}

func ubiquityDocumentsDir() (string, error) {
	if !appleCloudAvailable() {
		return "", ErrUnavailable
	}
	fm := ffi.GetID(objc.ID(ffi.GetClass("NSFileManager")), sel("defaultManager"))
	if fm == 0 {
		return "", ErrUnavailable
	}
	rootURL := ffi.GetIDOfID(fm, sel("URLForUbiquityContainerIdentifier:"), objc.ID(0))
	if rootURL == 0 {
		return "", ErrUnavailable
	}
	docsName := newNSString("Documents")
	defer ffi.Send(docsName, selRelease)
	docsURL := ffi.GetIDOfIDBool(rootURL, sel("URLByAppendingPathComponent:isDirectory:"), docsName, true)
	if docsURL == 0 {
		return "", ErrUnavailable
	}
	docsPath := goString(ffi.GetID(docsURL, sel("path")))
	if docsPath == "" {
		return "", ErrUnavailable
	}
	if err := os.MkdirAll(docsPath, 0o755); err != nil {
		return "", err
	}
	return docsPath, nil
}

func fileURLForPath(p string) objc.ID {
	ns := newNSString(p)
	defer ffi.Send(ns, selRelease)
	return ffi.GetIDOfID(objc.ID(ffi.GetClass("NSURL")), sel("fileURLWithPath:"), ns)
}

// checkAppleFileConflict inspects NSFileVersion.unresolvedConflictVersionsOfItemAtURL: for fullPath. If unresolved conflicts exist, it notifies registered OnConflict handlers and returns a *ConflictError.
func checkAppleFileConflict(name, fullPath string) *ConflictError {
	verCls := ffi.GetClass("NSFileVersion")
	if verCls == 0 {
		return nil
	}
	url := fileURLForPath(fullPath)
	if url == 0 {
		return nil
	}
	conflicts := ffi.GetIDOfID(objc.ID(verCls), sel("unresolvedConflictVersionsOfItemAtURL:"), url)
	if conflicts == 0 {
		return nil
	}
	n := ffi.GetUint(conflicts, selCount)
	if n == 0 {
		return nil
	}
	localData, _ := os.ReadFile(fullPath)
	var localTime time.Time
	if info, err := os.Stat(fullPath); err == nil {
		localTime = info.ModTime().UTC()
	}
	first := ffi.GetIDOfUint(conflicts, selObjectAtIdx, uint(0))
	remoteURL := ffi.GetID(first, sel("URL"))
	remotePath := goString(ffi.GetID(remoteURL, sel("path")))
	remoteData, _ := os.ReadFile(remotePath)
	remoteTime := nsDateToTime(ffi.GetID(first, sel("modificationDate")))

	conflict := Conflict{
		Name:       name,
		Local:      localData,
		Remote:     remoteData,
		LocalTime:  localTime,
		RemoteTime: remoteTime,
		Resolve: func(chosen []byte) error {
			return resolveAppleFileConflict(fullPath, chosen)
		},
	}
	dispatchAppleConflict(conflict)
	return &ConflictError{
		Key:        name,
		Local:      localData,
		Remote:     remoteData,
		LocalTime:  localTime,
		RemoteTime: remoteTime,
	}
}

func resolveAppleFileConflict(fullPath string, chosen []byte) (err error) {
	withAutoreleasePool(func() {
		if !appleCloudAvailable() {
			err = ErrUnavailable
			return
		}
		if werr := writeAtomicFile(fullPath, chosen); werr != nil {
			err = werr
			return
		}
		verCls := ffi.GetClass("NSFileVersion")
		if verCls == 0 {
			return
		}
		url := fileURLForPath(fullPath)
		conflicts := ffi.GetIDOfID(objc.ID(verCls), sel("unresolvedConflictVersionsOfItemAtURL:"), url)
		if conflicts != 0 {
			n := ffi.GetUint(conflicts, selCount)
			for i := range n {
				v := ffi.GetIDOfUint(conflicts, selObjectAtIdx, i)
				ffi.SendBool(v, sel("setResolved:"), true)
			}
		}
		var nsErr objc.ID
		ok := ffi.GetBoolOfIDPtr(objc.ID(verCls), sel("removeOtherVersionsOfItemAtURL:error:"), url, unsafe.Pointer(&nsErr))
		if !ok && nsErr != 0 {
			err = nsError(nsErr)
		}
	})
	return err
}

func writeAtomicFile(fullPath string, data []byte) error {
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".nsgo-cloud-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, fullPath); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return nil
}

const icloudPlaceholderSuffix = ".icloud"

// appleUbiquityDir and appleStartDownload are overridden only by tests in package cloud.
var (
	appleUbiquityDir   = ubiquityDocumentsDir
	appleStartDownload = startAppleDownload
)

// icloudPlaceholderName extracts the real file name from an Apple iCloud
// ubiquity placeholder (".<name>.icloud"). It returns ("", false) for
// ordinary files, NSGo temp files, and other dotfiles.
func icloudPlaceholderName(base string) (string, bool) {
	if len(base) <= 1+len(icloudPlaceholderSuffix) || !strings.HasPrefix(base, ".") || !strings.HasSuffix(base, icloudPlaceholderSuffix) {
		return "", false
	}
	name := base[1 : len(base)-len(icloudPlaceholderSuffix)]
	if name == "." || name == ".." || strings.HasPrefix(name, ".") {
		return "", false
	}
	return name, true
}

// icloudPlaceholderPath returns the iCloud placeholder path corresponding to
// fullPath (for example, "/dir/save.json" -> "/dir/.save.json.icloud").
func icloudPlaceholderPath(fullPath string) string {
	dir, base := filepath.Dir(fullPath), filepath.Base(fullPath)
	return filepath.Join(dir, "."+base+icloudPlaceholderSuffix)
}

func startAppleDownload(placeholder, full string) {
	fmCls := ffi.GetClass("NSFileManager")
	if fmCls == 0 {
		return
	}
	fm := ffi.GetID(objc.ID(fmCls), sel("defaultManager"))
	if fm == 0 {
		return
	}
	if url := fileURLForPath(placeholder); url != 0 {
		var nsErr objc.ID
		if ffi.GetBoolOfIDPtr(fm, sel("startDownloadingUbiquitousItemAtURL:error:"), url, unsafe.Pointer(&nsErr)) {
			return
		}
	}
	if url := fileURLForPath(full); url != 0 {
		var nsErr objc.ID
		ffi.SendIDPtr(fm, sel("startDownloadingUbiquitousItemAtURL:error:"), url, unsafe.Pointer(&nsErr))
	}
}

func readUbiquityFile(docsPath, name string, startDownload func(placeholder, full string)) ([]byte, error) {
	full := filepath.Join(docsPath, filepath.FromSlash(name))
	b, rerr := os.ReadFile(full)
	if rerr == nil {
		return b, nil
	}
	if !errors.Is(rerr, os.ErrNotExist) {
		return nil, rerr
	}
	placeholder := icloudPlaceholderPath(full)
	if info, serr := os.Stat(placeholder); serr == nil && !info.IsDir() {
		if startDownload != nil {
			startDownload(placeholder, full)
		}
		return nil, ErrDownloading
	}
	return nil, ErrNotFound
}

func listUbiquityDir(docsPath string) ([]string, error) {
	var out []string
	seen := map[string]struct{}{}
	err := filepath.WalkDir(docsPath, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		base := d.Name()
		target := p
		if strings.HasPrefix(base, ".") {
			realName, ok := icloudPlaceholderName(base)
			if !ok {
				return nil
			}
			target = filepath.Join(filepath.Dir(p), realName)
		}
		rel, rerr := filepath.Rel(docsPath, target)
		if rerr != nil {
			return rerr
		}
		slash := filepath.ToSlash(rel)
		if _, dup := seen[slash]; !dup {
			seen[slash] = struct{}{}
			out = append(out, slash)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(out)
	return out, nil
}

func platformReadFile(name string) (data []byte, err error) {
	withAutoreleasePool(func() {
		docsPath, e := appleUbiquityDir()
		if e != nil {
			err = e
			return
		}
		full := filepath.Join(docsPath, filepath.FromSlash(name))
		if ce := checkAppleFileConflict(name, full); ce != nil {
			err = ce
			return
		}
		data, err = readUbiquityFile(docsPath, name, appleStartDownload)
	})
	return data, err
}

func platformWriteFile(name string, data []byte) (err error) {
	withAutoreleasePool(func() {
		docsPath, e := ubiquityDocumentsDir()
		if e != nil {
			err = e
			return
		}
		full := filepath.Join(docsPath, filepath.FromSlash(name))
		err = writeAtomicFile(full, data)
	})
	return err
}

func platformDeleteFile(name string) (err error) {
	withAutoreleasePool(func() {
		docsPath, e := ubiquityDocumentsDir()
		if e != nil {
			err = e
			return
		}
		full := filepath.Join(docsPath, filepath.FromSlash(name))
		rerr := os.Remove(full)
		if rerr != nil && !errors.Is(rerr, os.ErrNotExist) {
			err = rerr
		}
	})
	return err
}

func platformListFiles() (names []string, err error) {
	withAutoreleasePool(func() {
		docsPath, e := appleUbiquityDir()
		if e != nil {
			err = e
			return
		}
		names, err = listUbiquityDir(docsPath)
	})
	return names, err
}

// Apple change & conflict observer registry.
var appleWatch struct {
	mu          sync.Mutex
	nextID      uint64
	generation  uint64
	watchers    map[uint64]func(ChangeEvent)
	conflicts   map[uint64]func(Conflict)
	kvObserver  objc.ID
	mdQuery     objc.ID
	mdObservers []objc.ID
}

// appleMainQueue returns the NSOperationQueue used to serialize NSMetadataQuery
// startQuery/stopQuery calls. Tests may swap it for a controlled serial queue.
var appleMainQueue = defaultAppleMainQueue

func defaultAppleMainQueue() objc.ID {
	opQueueCls := ffi.GetClass("NSOperationQueue")
	if opQueueCls == 0 {
		return 0
	}
	return ffi.GetID(objc.ID(opQueueCls), sel("mainQueue"))
}

func detachAppleObserversLocked() (kvObs, query objc.ID, mdObs []objc.ID) {
	kvObs = appleWatch.kvObserver
	query = appleWatch.mdQuery
	mdObs = appleWatch.mdObservers
	appleWatch.kvObserver = 0
	appleWatch.mdQuery = 0
	appleWatch.mdObservers = nil
	return kvObs, query, mdObs
}

func platformWatchChanges(onChange func(ChangeEvent)) func() {
	appleWatch.mu.Lock()
	if appleWatch.watchers == nil {
		appleWatch.watchers = map[uint64]func(ChangeEvent){}
	}
	appleWatch.nextID++
	id := appleWatch.nextID
	appleWatch.watchers[id] = onChange
	needStart := len(appleWatch.watchers) == 1
	var gen uint64
	if needStart {
		appleWatch.generation++
		gen = appleWatch.generation
	}
	appleWatch.mu.Unlock()

	if needStart {
		startAppleObservers(gen)
	}
	return sync.OnceFunc(func() {
		appleWatch.mu.Lock()
		delete(appleWatch.watchers, id)
		var kvObs, query objc.ID
		var mdObs []objc.ID
		if len(appleWatch.watchers) == 0 {
			appleWatch.generation++
			kvObs, query, mdObs = detachAppleObserversLocked()
		}
		appleWatch.mu.Unlock()
		if kvObs != 0 || query != 0 || len(mdObs) > 0 {
			stopAppleObservers(kvObs, query, mdObs)
		}
	})
}

func platformOnConflict(resolve func(Conflict)) func() {
	appleWatch.mu.Lock()
	if appleWatch.conflicts == nil {
		appleWatch.conflicts = map[uint64]func(Conflict){}
	}
	appleWatch.nextID++
	id := appleWatch.nextID
	appleWatch.conflicts[id] = resolve
	appleWatch.mu.Unlock()

	return func() {
		appleWatch.mu.Lock()
		delete(appleWatch.conflicts, id)
		appleWatch.mu.Unlock()
	}
}

func dispatchAppleChange(ev ChangeEvent) {
	appleWatch.mu.Lock()
	list := make([]func(ChangeEvent), 0, len(appleWatch.watchers))
	for _, fn := range appleWatch.watchers {
		list = append(list, fn)
	}
	appleWatch.mu.Unlock()
	for _, fn := range list {
		fn(ev)
	}
}

func dispatchAppleConflict(c Conflict) {
	appleWatch.mu.Lock()
	list := make([]func(Conflict), 0, len(appleWatch.conflicts))
	for _, fn := range appleWatch.conflicts {
		list = append(list, fn)
	}
	appleWatch.mu.Unlock()
	for _, fn := range list {
		fn(c)
	}
}

func startAppleObservers(gen uint64) {
	withAutoreleasePool(func() {
		appleWatch.mu.Lock()
		stale := appleWatch.generation != gen || len(appleWatch.watchers) == 0
		appleWatch.mu.Unlock()
		if stale {
			return
		}
		if !appleCloudAvailable() {
			return
		}
		centerCls := ffi.GetClass("NSNotificationCenter")
		if centerCls == 0 {
			return
		}
		center := ffi.GetID(objc.ID(centerCls), sel("defaultCenter"))
		if center == 0 {
			return
		}

		// 1. NSUbiquitousKeyValueStore external changes.
		store, err := kvDefaultStore()
		if err == nil && kvDidChangeNotification != 0 {
			block := objcblock.New(func(_ objc.Block, note objc.ID) {
				handleAppleKVChange(note)
			})
			obs := ffi.GetIDOfIDIDIDBlock(center, sel("addObserverForName:object:queue:usingBlock:"), kvDidChangeNotification, store, objc.ID(0), block)
			ffi.BlockRelease(block)
			if obs != 0 {
				ffi.Send(obs, selRetain)
				appleWatch.mu.Lock()
				if appleWatch.generation != gen || len(appleWatch.watchers) == 0 {
					appleWatch.mu.Unlock()
					ffi.SendID(center, sel("removeObserver:"), obs)
					ffi.Send(obs, selRelease)
					return
				}
				appleWatch.kvObserver = obs
				appleWatch.mu.Unlock()
				ffi.Send(store, sel("synchronize"))
			}
		}

		// 2. NSMetadataQuery for ubiquity document file changes & conflicts.
		startAppleMetadataQuery(center, gen)
	})
}

func startAppleMetadataQuery(center objc.ID, gen uint64) {
	queryCls := ffi.GetClass("NSMetadataQuery")
	predCls := ffi.GetClass("NSPredicate")
	arrCls := ffi.GetClass("NSArray")
	if queryCls == 0 || predCls == 0 || arrCls == 0 || mdScopeUbiquitousDocs == 0 || mdItemFSNameKey == 0 {
		return
	}
	query := ffi.GetID(ffi.GetID(objc.ID(queryCls), selAlloc), selInit)
	if query == 0 {
		return
	}
	scopes := ffi.GetIDOfID(objc.ID(arrCls), sel("arrayWithObject:"), mdScopeUbiquitousDocs)
	ffi.SendID(query, sel("setSearchScopes:"), scopes)
	fmtStr := newNSString("%K LIKE '*'")
	// predicateWithFormat: is variadic, whose arguments arm64 passes on the
	// stack rather than in registers: pass them as an array instead.
	args := ffi.GetIDOfID(objc.ID(arrCls), sel("arrayWithObject:"), mdItemFSNameKey)
	pred := ffi.GetIDOfIDID(objc.ID(predCls), sel("predicateWithFormat:argumentArray:"), fmtStr, args)
	ffi.Send(fmtStr, selRelease)
	ffi.SendID(query, sel("setPredicate:"), pred)

	var observers []objc.ID
	for _, pair := range []struct {
		note   objc.ID
		reason ChangeReason
	}{
		{mdDidFinishNote, ChangeInitialSync},
		{mdDidUpdateNote, ChangeServer},
	} {
		if pair.note == 0 {
			continue
		}
		reason := pair.reason
		b := objcblock.New(func(_ objc.Block, note objc.ID) {
			handleAppleMetadataQuery(query, note, reason)
		})
		obs := ffi.GetIDOfIDIDIDBlock(center, sel("addObserverForName:object:queue:usingBlock:"), pair.note, query, objc.ID(0), b)
		ffi.BlockRelease(b)
		if obs != 0 {
			observers = append(observers, ffi.GetID(obs, selRetain))
		}
	}

	mainQ := appleMainQueue()

	appleWatch.mu.Lock()
	if appleWatch.generation != gen || len(appleWatch.watchers) == 0 {
		appleWatch.mu.Unlock()
		for _, obs := range observers {
			ffi.SendID(center, sel("removeObserver:"), obs)
			ffi.Send(obs, selRelease)
		}
		ffi.Send(query, selRelease)
		return
	}
	appleWatch.mdQuery = query
	appleWatch.mdObservers = observers
	if mainQ != 0 {
		// Retain query for the queued start block before unlocking so stopAppleObservers
		// cannot release it out from under the pending main-queue operation.
		ffi.Send(query, selRetain)
	}
	appleWatch.mu.Unlock()

	// NSMetadataQuery must start and stop on a thread with an active run loop (the main queue).
	if mainQ != 0 {
		startBlock := objcblock.New(func(_ objc.Block) {
			defer ffi.Send(query, selRelease)
			appleWatch.mu.Lock()
			active := appleWatch.generation == gen && appleWatch.mdQuery == query
			appleWatch.mu.Unlock()
			if !active {
				return
			}
			ffi.Send(query, sel("startQuery"))
		})
		ffi.SendBlock(mainQ, sel("addOperationWithBlock:"), startBlock)
		ffi.BlockRelease(startBlock)
	}
}

func stopAppleMetadataQuery(query objc.ID) {
	if query == 0 {
		return
	}
	if mainQ := appleMainQueue(); mainQ != 0 {
		stopBlock := objcblock.New(func(_ objc.Block) {
			defer ffi.Send(query, selRelease)
			ffi.Send(query, sel("stopQuery"))
		})
		ffi.SendBlock(mainQ, sel("addOperationWithBlock:"), stopBlock)
		ffi.BlockRelease(stopBlock)
		return
	}
	ffi.Send(query, sel("stopQuery"))
	ffi.Send(query, selRelease)
}

func stopAppleObservers(kvObs, query objc.ID, mdObs []objc.ID) {
	withAutoreleasePool(func() {
		centerCls := ffi.GetClass("NSNotificationCenter")
		var center objc.ID
		if centerCls != 0 {
			center = ffi.GetID(objc.ID(centerCls), sel("defaultCenter"))
		}
		if kvObs != 0 {
			if center != 0 {
				ffi.SendID(center, sel("removeObserver:"), kvObs)
			}
			ffi.Send(kvObs, selRelease)
		}
		for _, obs := range mdObs {
			if obs != 0 {
				if center != 0 {
					ffi.SendID(center, sel("removeObserver:"), obs)
				}
				ffi.Send(obs, selRelease)
			}
		}
		if query != 0 {
			stopAppleMetadataQuery(query)
		}
	})
}

func handleAppleKVChange(note objc.ID) {
	if note == 0 {
		return
	}
	userInfo := ffi.GetID(note, sel("userInfo"))
	if userInfo == 0 {
		return
	}
	reason := ChangeServer
	if kvChangeReasonKey != 0 {
		if num := ffi.GetIDOfID(userInfo, sel("objectForKey:"), kvChangeReasonKey); num != 0 {
			switch ffi.GetInt(num, sel("integerValue")) {
			case 0:
				reason = ChangeServer
			case 1:
				reason = ChangeInitialSync
			case 2:
				reason = ChangeQuotaViolation
			case 3:
				reason = ChangeAccount
			}
		}
	}
	var keys []string
	if kvChangedKeysKey != 0 {
		if arr := ffi.GetIDOfID(userInfo, sel("objectForKey:"), kvChangedKeysKey); arr != 0 {
			n := ffi.GetUint(arr, selCount)
			keys = make([]string, 0, n)
			for i := range n {
				keys = append(keys, goString(ffi.GetIDOfUint(arr, selObjectAtIdx, i)))
			}
			slices.Sort(keys)
		}
	}
	dispatchAppleChange(ChangeEvent{Keys: keys, Reason: reason})
}

func handleAppleMetadataQuery(query, note objc.ID, reason ChangeReason) {
	if query == 0 {
		return
	}
	ffi.Send(query, sel("disableUpdates"))
	defer ffi.Send(query, sel("enableUpdates"))

	docsPath, err := ubiquityDocumentsDir()
	if err != nil {
		return
	}
	seen := map[string]bool{}
	var files []string
	collect := func(arr objc.ID) {
		if arr == 0 {
			return
		}
		n := ffi.GetUint(arr, selCount)
		for i := range n {
			item := ffi.GetIDOfUint(arr, selObjectAtIdx, i)
			if item == 0 || mdItemURLKey == 0 {
				continue
			}
			url := ffi.GetIDOfID(item, sel("valueForAttribute:"), mdItemURLKey)
			if url == 0 {
				continue
			}
			p := goString(ffi.GetID(url, sel("path")))
			if p == "" {
				continue
			}
			rel, rerr := filepath.Rel(docsPath, p)
			if rerr != nil || strings.HasPrefix(rel, "..") {
				continue
			}
			rel = filepath.ToSlash(rel)
			if !seen[rel] {
				seen[rel] = true
				files = append(files, rel)
				// Surface any unresolved iCloud file version conflicts immediately.
				checkAppleFileConflict(rel, p)
			}
		}
	}
	if reason == ChangeInitialSync {
		collect(ffi.GetID(query, sel("results")))
	} else if note != 0 {
		if info := ffi.GetID(note, sel("userInfo")); info != 0 {
			for _, k := range []objc.ID{mdUpdateAddedKey, mdUpdateChangedKey, mdUpdateRemovedKey} {
				if k != 0 {
					collect(ffi.GetIDOfID(info, sel("objectForKey:"), k))
				}
			}
		}
	}
	if len(files) == 0 {
		return
	}
	slices.Sort(files)
	dispatchAppleChange(ChangeEvent{Files: files, Reason: reason})
}
