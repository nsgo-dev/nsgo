//go:build windows

package windows

import (
	"os"
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// The app's Jump List (core.Scope.SetDockMenu) and recent documents (core.Scope.AddRecentFile).

var (
	clsidDestinationList         = parseGUID("77f10cf0-3db5-4966-b520-b7c54fd35ed6")
	iidCustomDestinationList     = parseGUID("6332debf-87b5-4670-90c0-5e57b408a49e")
	clsidApplicationDestinations = parseGUID("86c14003-4d6b-4ef3-a7b4-0506663b2e68")
	iidApplicationDestinations   = parseGUID("12337d35-94c6-48a0-bce7-6a9c69d4d600")
	clsidObjectCollection        = parseGUID("2d3468c1-36a7-43b6-ac24-d3f02fd9607a")
	iidObjectCollection          = parseGUID("5632b1a4-e38a-400a-928a-d4cd63230295")
	iidObjectArray               = parseGUID("92ca9dcd-5622-4bba-a805-5e9f541bd8c9")
	pkeyTitle                    = propertyKey{fmtid: parseGUID("f29f85e0-4ff9-1068-ab91-08002b27b3d9"), pid: 2}
)

const (
	knownCategoryRecent = 2 // KDC_RECENT
	shardPathW          = 3 // SHARD_PATHW
)

// dockTaskArgument starts the argument a Jump List task starts the app's exe with, a launch flag the backend takes out of os.Args (Options.DockTask); the rest is the label of the app icon menu's item it chooses. A label rather than the item's ID, which the next run of the app numbers anew.
const dockTaskArgument = "--nsgo-dock-menu="

// jumpTasks are the app icon menu's entries the Jump List was written from last.
var jumpTasks []driver.MenuEntry

// setProcessAppUserModelID gives the process the app's AppUserModelID, which the installer stamps on the Start menu shortcut and toasts use, so the taskbar button, the shortcut and the Jump List are the one app's, though it was started from its exe. An app without an ID keeps the one Windows makes from its exe's path.
func setProcessAppUserModelID(id string) {
	if id == "" {
		return
	}
	if hr := ffi.SetCurrentProcessExplicitAppUserModelID(wide(id)); failed(hr) {
		logging.Errorf("nsgo: SetCurrentProcessExplicitAppUserModelID: %#x", uint32(hr))
	}
}

// jumpTask reports whether e is a Jump List task: an enabled top-level action with a label, as tasks have no submenus, separators or check marks.
func jumpTask(e driver.MenuEntry) bool {
	return e.ID != 0 && e.Label != "" && !e.Disabled && !e.Separator && len(e.Items) == 0
}

// setDockMenu writes the app's Jump List: the top-level actions of entries as tasks, each starting the app's exe with dockTaskArgument and its label, and the Recent category of the documents AddRecentFile noted. Without a task it deletes the list, which leaves the one Windows makes itself.
func (w *window) setDockMenu(entries []driver.MenuEntry) {
	jumpTasks = entries
	if w.opts.test != nil {
		return
	}
	var tasks []driver.MenuEntry
	for _, e := range entries {
		if jumpTask(e) {
			tasks = append(tasks, e)
		}
	}
	list := newCOMObject(&clsidDestinationList, &iidCustomDestinationList)
	if list == nil {
		return
	}
	defer list.release()
	var appID *uint16
	if w.opts.ID != "" {
		appID = wide(w.opts.ID)
		if hr := ffi.DestinationListSetAppID(list.ptr(), appID); failed(hr) {
			logging.Errorf("nsgo: Jump List: SetAppID: %#x", uint32(hr))
			return
		}
	}
	if len(tasks) == 0 {
		ffi.DestinationListDeleteList(list.ptr(), appID)
		return
	}
	exe, err := os.Executable()
	if err != nil {
		logging.Errorf("nsgo: Jump List: %v", err)
		return
	}
	var slots uint32
	var removed *comObject
	if hr := ffi.DestinationListBeginList(list.ptr(), &slots, unsafe.Pointer(&iidObjectArray), unsafe.Pointer(&removed)); failed(hr) {
		logging.Errorf("nsgo: Jump List: BeginList: %#x", uint32(hr))
		return
	}
	removed.release()
	collection := newCOMObject(&clsidObjectCollection, &iidObjectCollection)
	if collection == nil {
		ffi.DestinationListAbortList(list.ptr())
		return
	}
	defer collection.release()
	for _, e := range tasks {
		if link := taskLink(exe, e.Label); link != nil {
			ffi.ObjectCollectionAddObject(collection.ptr(), link.ptr())
			link.release()
		}
	}
	// It fails while the app is registered for no file type, and the list goes without the category.
	ffi.DestinationListAppendKnownCategory(list.ptr(), knownCategoryRecent)
	step, hr := "AddUserTasks", ffi.DestinationListAddUserTasks(list.ptr(), collection.ptr())
	if !failed(hr) {
		step, hr = "CommitList", ffi.DestinationListCommitList(list.ptr())
	}
	if failed(hr) {
		logging.Errorf("nsgo: Jump List: %s: %#x", step, uint32(hr))
		ffi.DestinationListAbortList(list.ptr())
	}
}

// taskLink returns a shell link that starts exe to choose the task labeled label, titled label and with the exe's icon, nil if it cannot be made.
func taskLink(exe, label string) *comObject {
	link := newCOMObject(&clsidShellLink, &iidShellLink)
	if link == nil {
		return nil
	}
	store := link.query(&iidPropertyStore)
	if store == nil {
		link.release()
		return nil
	}
	defer store.release()
	path, args, title := wide(exe), wide(syscall.EscapeArg(dockTaskArgument+label)), wide(label)
	// A task shows its link's System.Title.
	titleVariant := propVariant{vt: 31, value: unsafe.Pointer(title)} // VT_LPWSTR
	ok := !failed(ffi.ShellLinkSetPath(link.ptr(), path)) &&
		!failed(ffi.ShellLinkSetArguments(link.ptr(), args)) &&
		!failed(ffi.ShellLinkSetIconLocation(link.ptr(), path, 0)) &&
		!failed(ffi.PropertyStoreSetValue(store.ptr(), unsafe.Pointer(&pkeyTitle), unsafe.Pointer(&titleVariant))) &&
		!failed(ffi.PropertyStoreCommit(store.ptr()))
	if !ok {
		link.release()
		return nil
	}
	return link
}

// recentFile adds path to the documents the shell keeps as recent, which the Jump List's Recent category shows for the file types the app is registered for, or forgets the app's when clearRecent, leaving other apps'.
func (w *window) recentFile(path string, clearRecent bool) {
	if w.opts.test != nil {
		return
	}
	if !clearRecent {
		ffi.SHAddToRecentDocs(shardPathW, wide(path))
		return
	}
	dests := newCOMObject(&clsidApplicationDestinations, &iidApplicationDestinations)
	if dests == nil {
		return
	}
	defer dests.release()
	if w.opts.ID != "" {
		if hr := ffi.ApplicationDestinationsSetAppID(dests.ptr(), wide(w.opts.ID)); failed(hr) {
			logging.Errorf("nsgo: recent documents: SetAppID: %#x", uint32(hr))
			return
		}
	}
	ffi.ApplicationDestinationsRemoveAll(dests.ptr())
}

func newCOMObject(clsid, iid *guid) *comObject {
	var object *comObject
	hr := ffi.CoCreateInstance(unsafe.Pointer(clsid), 0, clsctxInprocServer, unsafe.Pointer(iid), unsafe.Pointer(&object))
	if failed(hr) {
		logging.Errorf("nsgo: CoCreateInstance: %#x", uint32(hr))
		return nil
	}
	return object
}
