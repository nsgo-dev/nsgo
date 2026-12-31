//go:build windows

package systrash

import (
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

const supported = true

var errUnsupported error

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	ole32                     = syscall.NewLazyDLL("ole32.dll")
	shell32                   = syscall.NewLazyDLL("shell32.dll")
	getFinalPathNameByHandleW = kernel32.NewProc("GetFinalPathNameByHandleW")
	getDiskFreeSpaceExW       = kernel32.NewProc("GetDiskFreeSpaceExW")
	coInitializeEx            = ole32.NewProc("CoInitializeEx")
	coUninitialize            = ole32.NewProc("CoUninitialize")
	coCreateInstance          = ole32.NewProc("CoCreateInstance")
	coTaskMemFree             = ole32.NewProc("CoTaskMemFree")
	shCreateItemFromParsing   = shell32.NewProc("SHCreateItemFromParsingName")
)

type guid struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

var (
	iidUnknown                   = guid{0x00000000, 0x0000, 0x0000, [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	clsidFileOperation           = guid{0x3AD05575, 0x8857, 0x4850, [8]byte{0x92, 0x77, 0x11, 0xB8, 0x5B, 0xDB, 0x8E, 0x09}}
	iidFileOperation             = guid{0x947AAB5F, 0x0A5C, 0x4C13, [8]byte{0xB4, 0xD6, 0x4B, 0xF7, 0x83, 0x6F, 0xC9, 0xF8}}
	iidFileOperationProgressSink = guid{0x04B0F1A7, 0x9490, 0x44BC, [8]byte{0x96, 0xE1, 0x42, 0x96, 0xA3, 0x12, 0x52, 0xE2}}
	iidShellItem                 = guid{0x43826D1E, 0xE718, 0x42EE, [8]byte{0xBC, 0x55, 0xA1, 0xE2, 0x61, 0xC3, 0x7B, 0xFE}}
)

const (
	comRelease                           = 2
	shellItemGetName                     = 5
	fileOperationSetOperationFlags       = 5
	fileOperationDeleteItem              = 18
	fileOperationPerformOperations       = 21
	fileOperationGetAnyOperationsAborted = 22

	clsctxInprocServer         = 1
	sigdnFileSysPath           = 0x80058000
	sOK                        = 0
	eNoInterface               = 0x80004002
	eAbort                     = 0x80004004
	rpcEChangedMode            = 0x80010106
	fofAllowUndo               = 0x40
	fofNoUI                    = 0x4 | 0x10 | 0x400 | 0x200 // FOF_NO_UI: FOF_SILENT, FOF_NOCONFIRMATION, FOF_NOERRORUI and FOF_NOCONFIRMMKDIR
	fofxRecycleOnDelete        = 0x00080000
	tsfDeleteRecycleIfPossible = 0x80 // TSF_DELETE_RECYCLE_IF_POSSIBLE
)

type comObject struct{ vtbl *[32]uintptr }

//go:uintptrescapes
func (o *comObject) call(method int, args ...uintptr) uintptr {
	var buf [8]uintptr
	all := append(buf[:0], uintptr(unsafe.Pointer(o)))
	r, _, _ := syscall.SyscallN(o.vtbl[method], append(all, args...)...)
	return r
}

func (o *comObject) release() {
	if o != nil {
		o.call(comRelease)
	}
}

func (o *comObject) ptr() uintptr { return uintptr(unsafe.Pointer(o)) }

func failed(hr uintptr) bool { return int32(hr) < 0 }

type hrError struct {
	what string
	hr   uint32
}

func (e hrError) Error() string {
	return e.what + ": HRESULT 0x" + strconv.FormatUint(uint64(e.hr), 16)
}

func hresultError(what string, hr uintptr) error {
	return hrError{what: what, hr: uint32(hr)}
}

func wide(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		p, _ = syscall.UTF16PtrFromString("")
	}
	return p
}

func takeString(p *uint16) string {
	if p == nil {
		return ""
	}
	defer coTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	n := 0
	for at := unsafe.Pointer(p); *(*uint16)(at) != 0; at = unsafe.Add(at, 2) {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n))
}

func regDWORDIn(root syscall.Handle, path, name string, fallback uint32) uint32 {
	var key syscall.Handle
	if syscall.RegOpenKeyEx(root, wide(path), 0, syscall.KEY_READ, &key) != nil {
		return fallback
	}
	defer syscall.RegCloseKey(key)
	var value, kind uint32
	size := uint32(unsafe.Sizeof(value))
	if syscall.RegQueryValueEx(key, wide(name), nil, &kind, (*byte)(unsafe.Pointer(&value)), &size) != nil ||
		kind != syscall.REG_DWORD {
		return fallback
	}
	return value
}

// recycleSink is IFileOperationProgressSink, implemented in Go. The operation
// calls it on the STA thread while it performs, and moveCOM keeps it pinned
// until the operation is released, so nothing is freed when it is released.
type recycleSink struct {
	vtbl *[19]uintptr
	refs atomic.Int32
	// refused is whether an item would have been deleted permanently. deleted is
	// whether PostDeleteItem ran, with the delete's result, whether the item
	// went to the Recycle Bin and its path there.
	refused, deleted, recycled bool
	result                     uint32
	at                         string
}

func recycleSinkQueryInterface(s *recycleSink, iid *guid, out *unsafe.Pointer) uintptr {
	if *iid == iidUnknown || *iid == iidFileOperationProgressSink {
		*out = unsafe.Pointer(s)
		s.refs.Add(1)
		return sOK
	}
	*out = nil
	return eNoInterface
}

func recycleSinkAddRef(s *recycleSink) uintptr { return uintptr(s.refs.Add(1)) }

func recycleSinkRelease(s *recycleSink) uintptr { return uintptr(s.refs.Add(-1)) }

// recycleSinkPreDelete cancels the operation before an item the shell would
// delete instead of recycling: one on a volume without a Recycle Bin, such as a
// network share, any when the user has the Recycle Bin remove files at once,
// and each item of a folder over the Recycle Bin's size, which the shell then
// deletes one by one without TSF_DELETE_RECYCLE_IF_POSSIBLE. A single file over
// the Recycle Bin's size has that flag and is deleted within the same call,
// which is why move checks a file's size first. The flags are a DWORD, whose
// register's upper half is undefined.
func recycleSinkPreDelete(s *recycleSink, flags uintptr, item *comObject) uintptr {
	if uint32(flags)&tsfDeleteRecycleIfPossible == 0 {
		s.refused = true
		return eAbort
	}
	return sOK
}

// recycleSinkPostDelete records the delete's HRESULT, a 32-bit value, and the
// item now in the Recycle Bin, nil when it was deleted for good.
func recycleSinkPostDelete(s *recycleSink, flags uintptr, item *comObject, hr uintptr, created *comObject) uintptr {
	s.deleted, s.result, s.recycled = true, uint32(hr), created != nil
	if created != nil {
		var name *uint16
		if !failed(created.call(shellItemGetName, sigdnFileSysPath, uintptr(unsafe.Pointer(&name)))) {
			s.at = takeString(name)
		}
	}
	return sOK
}

var (
	recycleSinkOnce sync.Once
	recycleSinkVtbl [19]uintptr
)

// initRecycleSinkVtbl builds IFileOperationProgressSink's vtable on first use:
// PreDeleteItem refuses an item the Recycle Bin cannot take, PostDeleteItem
// records the outcome, and the rest accept. Each callback takes exactly the
// method's arguments, which 386's stdcall pops.
func initRecycleSinkVtbl() *[19]uintptr {
	recycleSinkOnce.Do(func() {
		recycleSinkVtbl = [19]uintptr{
			syscall.NewCallback(recycleSinkQueryInterface),
			syscall.NewCallback(recycleSinkAddRef),
			syscall.NewCallback(recycleSinkRelease),
			syscall.NewCallback(func(s *recycleSink) uintptr { return sOK }),                                                       // StartOperations
			syscall.NewCallback(func(s *recycleSink, hr uintptr) uintptr { return sOK }),                                           // FinishOperations
			syscall.NewCallback(func(s *recycleSink, flags, item, name uintptr) uintptr { return sOK }),                            // PreRenameItem
			syscall.NewCallback(func(s *recycleSink, flags, item, name, hr, created uintptr) uintptr { return sOK }),               // PostRenameItem
			syscall.NewCallback(func(s *recycleSink, flags, item, dest, name uintptr) uintptr { return sOK }),                      // PreMoveItem
			syscall.NewCallback(func(s *recycleSink, flags, item, dest, name, hr, created uintptr) uintptr { return sOK }),         // PostMoveItem
			syscall.NewCallback(func(s *recycleSink, flags, item, dest, name uintptr) uintptr { return sOK }),                      // PreCopyItem
			syscall.NewCallback(func(s *recycleSink, flags, item, dest, name, hr, created uintptr) uintptr { return sOK }),         // PostCopyItem
			syscall.NewCallback(recycleSinkPreDelete),                                                                              // PreDeleteItem
			syscall.NewCallback(recycleSinkPostDelete),                                                                             // PostDeleteItem
			syscall.NewCallback(func(s *recycleSink, flags, dest, name uintptr) uintptr { return sOK }),                            // PreNewItem
			syscall.NewCallback(func(s *recycleSink, flags, dest, name, template, attrs, hr, item uintptr) uintptr { return sOK }), // PostNewItem
			syscall.NewCallback(func(s *recycleSink, total, done uintptr) uintptr { return sOK }),                                  // UpdateProgress
			syscall.NewCallback(func(s *recycleSink) uintptr { return sOK }),                                                       // ResetTimer
			syscall.NewCallback(func(s *recycleSink) uintptr { return sOK }),                                                       // PauseTimer
			syscall.NewCallback(func(s *recycleSink) uintptr { return sOK }),                                                       // ResumeTimer
		}
	})
	return &recycleSinkVtbl
}

// recycleBinTakes reports whether the Recycle Bin keeps the item at path rather
// than deleting it for good, which Windows does to a file over the bin's size
// without telling IFileOperation's sink first: PreDeleteItem has the same flags
// as for a file it recycles, and FOF_WANTNUKEWARNING asks the user. The bin's
// size is the MaxCapacity Explorer keeps, in megabytes, under HKEY_CURRENT_USER
// for the GUID of the volume the item is on, through junctions, mounted folders
// and subst drives, capped by the RecycleBinSize policy's percentage of the
// volume where one is set. It answers false when it cannot tell, as on a
// network share, which has no volume GUID, or a volume whose bin Explorer has
// not sized. A folder it answers true for: the shell sizes a folder before
// recycling it and deletes one too large item by item, which the progress sink
// refuses. err is why the item could not be read.
func recycleBinTakes(path string) (bool, error) {
	// The item itself, not what a symbolic link at path points to: the shell recycles the link.
	h, err := syscall.CreateFile(wide(path), 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil,
		syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS|syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return false, err
	}
	defer syscall.CloseHandle(h)
	var info syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(h, &info); err != nil {
		return false, err
	}
	if info.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0 {
		return true, nil
	}
	const volumeNameGUID = 0x1 // VOLUME_NAME_GUID
	name := make([]uint16, len(path)+64)
	for {
		r, _, _ := getFinalPathNameByHandleW.Call(uintptr(h), uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)), volumeNameGUID)
		if r == 0 {
			return false, nil
		}
		if int(r) < len(name) {
			name = name[:r]
			break
		}
		// r is the length it needs, with the terminating NUL.
		name = make([]uint16, r)
	}
	// The name is \\?\Volume{GUID}\ and the item's path on the volume.
	final := syscall.UTF16ToString(name)
	const prefix = `\\?\Volume`
	end := strings.IndexByte(final, '}')
	if !strings.HasPrefix(final, prefix+"{") || end < 0 {
		return false, nil
	}
	root := wide(final[:end+1] + `\`)
	maxMB := regDWORDIn(syscall.HKEY_CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Explorer\BitBucket\Volume\`+final[len(prefix):end+1], "MaxCapacity", 0)
	const policies = `Software\Microsoft\Windows\CurrentVersion\Policies\Explorer`
	percent := min(regDWORDIn(syscall.HKEY_CURRENT_USER, policies, "RecycleBinSize", 100), regDWORDIn(syscall.HKEY_LOCAL_MACHINE, policies, "RecycleBinSize", 100))
	var free, total, totalFree uint64
	getDiskFreeSpaceExW.Call(uintptr(unsafe.Pointer(root)), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&totalFree)))
	return recycleBinKeeps(uint64(info.FileSizeHigh)<<32|uint64(info.FileSizeLow), maxMB, percent, total), nil
}

// move has the shell move path to the Recycle Bin without UI, as IFileOperation
// does with FOFX_RECYCLEONDELETE, and returns ErrNoTrash, leaving path where it
// is, when the Recycle Bin cannot take it: FOF_ALLOWUNDO alone recycles only if
// possible and silently deletes the rest for good. It refuses a file the
// Recycle Bin may not keep before the operation, as recycleBinTakes tells, and
// the progress sink refuses the rest. It returns the item's path in the Recycle
// Bin when the shell gives one.
func move(path string) (string, error) {
	what := "Windows could not move " + path + " to the Recycle Bin"
	if takes, err := recycleBinTakes(path); err != nil {
		return "", fmt.Errorf("%s: %w", what, err)
	} else if !takes {
		return "", ErrNoTrash
	}
	return moveCOM(path, what, true)
}

func moveCOM(path, what string, allowRetry bool) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	const (
		coinitApartmentThreaded = 0x2
		coinitDisableOle1DDE    = 0x4
	)
	hr, _, _ := coInitializeEx.Call(0, coinitApartmentThreaded|coinitDisableOle1DDE)
	if uint32(hr) == rpcEChangedMode {
		if !allowRetry {
			return "", hresultError(what, hr)
		}
		// The calling OS thread is already initialized as MTA; IFileOperation
		// needs an STA thread. Because this goroutine stays locked to the MTA
		// thread while waiting, the new goroutine runs on another OS thread.
		type result struct {
			at  string
			err error
		}
		ch := make(chan result, 1)
		go func() {
			at, err := moveCOM(path, what, false)
			ch <- result{at: at, err: err}
		}()
		r := <-ch
		return r.at, r.err
	}
	if failed(hr) {
		return "", hresultError(what, hr)
	}
	defer coUninitialize.Call()

	sink := &recycleSink{vtbl: initRecycleSinkVtbl()}
	var pinner runtime.Pinner
	pinner.Pin(sink)
	defer pinner.Unpin()
	// The operation holds the sink until it is released, which the deferred release below does first.
	defer runtime.KeepAlive(sink)

	var op *comObject
	if hr, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(&clsidFileOperation)), 0, clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidFileOperation)), uintptr(unsafe.Pointer(&op))); failed(hr) || op == nil {
		return "", hresultError(what, hr)
	}
	defer op.release()

	var item *comObject
	hr, _, _ = shCreateItemFromParsing.Call(uintptr(unsafe.Pointer(wide(path))), 0,
		uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&item)))
	if failed(hr) || item == nil {
		return "", hresultError(what, hr)
	}
	defer item.release()

	if hr = op.call(fileOperationSetOperationFlags, fofAllowUndo|fofNoUI|fofxRecycleOnDelete); !failed(hr) {
		if hr = op.call(fileOperationDeleteItem, item.ptr(), uintptr(unsafe.Pointer(sink))); !failed(hr) {
			hr = op.call(fileOperationPerformOperations)
		}
	}
	var aborted int32
	op.call(fileOperationGetAnyOperationsAborted, uintptr(unsafe.Pointer(&aborted)))
	switch {
	case sink.refused:
		return "", ErrNoTrash
	case failed(hr):
		return "", hresultError(what, hr)
	case sink.deleted && failed(uintptr(sink.result)):
		return "", hresultError(what, uintptr(sink.result))
	case aborted != 0 || !sink.deleted:
		return "", errors.New(what)
	case !sink.recycled:
		return "", errors.New("Windows deleted " + path + " instead of moving it to the Recycle Bin")
	default:
		return sink.at, nil
	}
}
