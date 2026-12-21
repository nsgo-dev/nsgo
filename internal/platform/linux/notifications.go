//go:build linux && !android

package linux

import (
	"context"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// System notifications through the desktop's notification server, org.freedesktop.Notifications on the session bus, which GNOME, KDE and the other desktops run: a notification of an app's ID replaces the server's one of that ID, its default action is its press, and its actions are the others, keyed "a:" and their ID, where the server lists "actions" in its capabilities. The first reply action is the server's inline reply where it lists "inline-reply", as KDE Plasma does, whose NotificationReplied signal brings the text. The server needs no permission, so the app may show them where one runs. The badge goes to launchers that follow Unity's LauncherEntry API; others show none.

var bindNotificationsOnce sync.Once

func bindNotifications() {
	bindNotificationsOnce.Do(func() {
		bindInputSources()
		bindSym(&ffi.Sym.GVariantNewUint32, glibLib, "g_variant_new_uint32")
		bindSym(&ffi.Sym.GVariantNewInt32, glibLib, "g_variant_new_int32")
		bindSym(&ffi.Sym.GVariantNewDouble, glibLib, "g_variant_new_double")
		bindSym(&ffi.Sym.GVariantNewArray, glibLib, "g_variant_new_array")
		bindSym(&ffi.Sym.GVariantNewFixedArray, glibLib, "g_variant_new_fixed_array")
		bindSym(&ffi.Sym.GVariantNewDictEntry, glibLib, "g_variant_new_dict_entry")
		bindSym(&ffi.Sym.GVariantNewVariant, glibLib, "g_variant_new_variant")
		bindSym(&ffi.Sym.GVariantGetInt32, glibLib, "g_variant_get_int32")
		bindSym(&ffi.Sym.GVariantGetUint32, glibLib, "g_variant_get_uint32")
		bindSym(&ffi.Sym.GVariantTypeNew, glibLib, "g_variant_type_new")
		bindSym(&ffi.Sym.GVariantTypeFree, glibLib, "g_variant_type_free")
		bindSym(&ffi.Sym.GDbusConnectionSignalSubscribe, gioLib, "g_dbus_connection_signal_subscribe")
	})
}

const (
	notifyName  = "org.freedesktop.Notifications"
	notifyPath  = "/org/freedesktop/Notifications"
	notifyIface = "org.freedesktop.Notifications"
)

// notices maps the app's notification IDs to the server's and back, the server's to the ID of their inline reply action, and keeps the window whose engine hears the presses: the first that showed one. The server's calls run off the main thread, its signals on it.
var notices struct {
	mu         sync.Mutex
	server     map[string]uint32
	app        map[uint32]string
	reply      map[uint32]string
	window     *window
	subscribed bool
	scheduler  *linuxNotificationScheduler
}

// notifyActionKey prefixes an action's ID in the key the server reports it by, apart from its "default" and "inline-reply".
const notifyActionKey = "a:"

// notifyCapabilities are the capabilities the notification server lists, read once: none where no server runs.
var (
	notifyCapabilitiesOnce sync.Once
	notifyCapabilitiesVal  map[string]bool
)

func notifyCapabilities() map[string]bool {
	notifyCapabilitiesOnce.Do(func() {
		notifyCapabilitiesVal = func() map[string]bool {
			bindNotifications()
			caps := map[string]bool{}
			bus := sessionBus()
			if bus == 0 {
				return caps
			}
			reply := dbusCall(bus, notifyName, notifyPath, notifyIface, "GetCapabilities")
			if reply == 0 {
				return caps
			}
			defer ffi.GVariantUnref(reply)
			list := ffi.GVariantGetChildValue(reply, 0)
			defer ffi.GVariantUnref(list)
			for _, c := range variantStringArray(list) {
				caps[c] = true
			}
			return caps
		}()
	})
	return notifyCapabilitiesVal
}

func noticeScheduler() *linuxNotificationScheduler {
	notices.mu.Lock()
	defer notices.mu.Unlock()
	if notices.scheduler == nil {
		notices.scheduler = newLinuxNotificationScheduler(
			func() bool {
				bus := sessionBus()
				if bus == 0 {
					return false
				}
				reply := dbusCall(bus, notifyName, notifyPath, notifyIface, "GetServerInformation")
				if reply == 0 {
					return false
				}
				ffi.GVariantUnref(reply)
				return true
			},
			func(appID string, n driver.Notification) bool {
				bus := sessionBus()
				return bus != 0 && showNotice(bus, appID, n)
			},
			closeShownNotices,
			func(fn func()) { notifyQueue().enqueue(fn) },
		)
	}
	return notices.scheduler
}

// stopScheduledNotifications stops all in-app notification timers as the app ends.
func stopScheduledNotifications() {
	notices.mu.Lock()
	sched := notices.scheduler
	notices.scheduler = nil
	notices.mu.Unlock()
	if sched != nil {
		sched.Stop()
	}
}

func closeShownNotices(id string) {
	notices.mu.Lock()
	var ids []uint32
	if id == "" {
		for _, sid := range notices.server {
			ids = append(ids, sid)
		}
		clear(notices.server)
	} else if sid, ok := notices.server[id]; ok {
		ids = append(ids, sid)
		delete(notices.server, id)
	}
	notices.mu.Unlock()
	if bus := sessionBus(); bus != 0 {
		for _, sid := range ids {
			gVariantUnrefNonZero(dbusCall(bus, notifyName, notifyPath, notifyIface, "CloseNotification", ffi.GVariantNewUint32(sid)))
		}
	}
}

// notificationPermissionGuide answers a PermissionGuide (or check) for notifications on Linux from the notification daemon's availability.
func (w *window) notificationPermissionGuide(id uint32) {
	bindNotifications()
	e := w.engine
	notifyQueue().enqueue(func() {
		st := driver.PermissionUnavailable
		if bus := sessionBus(); bus != 0 {
			if reply := dbusCall(bus, notifyName, notifyPath, notifyIface, "GetServerInformation"); reply != 0 {
				ffi.GVariantUnref(reply)
				st = driver.PermissionGranted
			}
		}
		e.Dispatch(driver.Event{Kind: driver.EventPermission, Count: id, Index: st})
	})
}

// notify carries out a notification's item: the calls go to the server
// off the main thread, one item at a time and in order.
func (w *window) notify(it *driver.MountItem) {
	bindNotifications()
	notices.mu.Lock()
	if notices.window == nil || notices.window.closing.Load() {
		notices.window = w
	}
	if !notices.subscribed {
		notices.subscribed = true
		notices.server, notices.app, notices.reply = map[string]uint32{}, map[uint32]string{}, map[uint32]string{}
		if bus := sessionBus(); bus != 0 {
			ffi.GDbusConnectionSignalSubscribe(bus, cstr(notifyName), cstr(notifyIface), cstr("ActionInvoked"),
				cstr(notifyPath), nil, 0, cbNotificationAction, 0, 0)
			ffi.GDbusConnectionSignalSubscribe(bus, cstr(notifyName), cstr(notifyIface), cstr("NotificationReplied"),
				cstr(notifyPath), nil, 0, cbNotificationReplied, 0, 0)
			ffi.GDbusConnectionSignalSubscribe(bus, cstr(notifyName), cstr(notifyIface), cstr("NotificationClosed"),
				cstr(notifyPath), nil, 0, cbNotificationClosed, 0, 0)
		}
	}
	notices.mu.Unlock()
	item, e, appID := *it, w.engine, w.opts.ID
	switch item.Kind {
	case driver.ItemBadge:
		count := item.Count
		notifyQueue().enqueueBadge(appID, count, func(id string, c uint32) {
			setLauncherBadge(sessionBus(), id, c)
		})
	case driver.ItemTaskProgress:
		progress := *item.Progress()
		notifyQueue().enqueueProgress(appID, progress, func(id string, p driver.TaskProgress) {
			setLauncherProgress(sessionBus(), id, p)
		})
	default:
		notifyQueue().enqueue(func() {
			bus := sessionBus()
			switch item.Kind {
			case driver.ItemNotificationPermission:
				p := driver.NotificationsUnavailable
				if bus != 0 {
					if reply := dbusCall(bus, notifyName, notifyPath, notifyIface, "GetServerInformation"); reply != 0 {
						ffi.GVariantUnref(reply)
						p = driver.NotificationsGranted
					}
				}
				e.Dispatch(driver.Event{Kind: driver.EventNotification, Count: item.Count, Index: p})
			case driver.ItemShowNotification:
				shown := noticeScheduler().Show(appID, *item.Notification())
				e.Dispatch(driver.Event{Kind: driver.EventNotification, Count: item.Count, Finished: shown})
			case driver.ItemCloseNotification:
				noticeScheduler().Close(item.Value)
			}
		})
	}
}

// setLauncherBadge shows count on the app's launcher icon where the launcher follows Unity's LauncherEntry API: Ubuntu's dock, Plasma's task manager and Dash to Dock. That API is a signal the app emits, Update(app_uri, properties), naming its desktop entry; launchers listen for it from any object path. Desktops without such a launcher ignore it.
func setLauncherBadge(bus uintptr, appID string, count uint32) {
	if bus == 0 || appID == "" {
		return
	}
	bindLauncherEntry()
	str := func(s string) uintptr { return ffi.GVariantNewString(cstr(s)) }
	entries := []uintptr{
		ffi.GVariantNewDictEntry(str("count"), ffi.GVariantNewVariant(ffi.GVariantNewInt64(int64(count)))),
		ffi.GVariantNewDictEntry(str("count-visible"), ffi.GVariantNewVariant(ffi.GVariantNewBoolean(boolInt(count != 0)))),
	}
	t := ffi.GVariantTypeNew(cstr("{sv}"))
	defer ffi.GVariantTypeFree(t)
	args := []uintptr{str(launcherEntryURI(appID)), ffi.GVariantNewArray(t, &entries[0], uintptr(len(entries)))}
	params := ffi.GVariantNewTuple(&args[0], uintptr(len(args)))
	var err uintptr
	ffi.GDbusConnectionEmitSignal(bus, nil, cstr(launcherEntryPath(appID)), cstr("com.canonical.Unity.LauncherEntry"), cstr("Update"), params, &err)
	if err != 0 {
		ffi.GErrorFree(err)
	}
}

// launcherProgressCall is the call of the progress the launcher entry shows, whichever surface sent it; only the notification queue reads and writes it.
var launcherProgressCall uint64

// setLauncherProgress updates the LauncherEntry progress properties. Unity's protocol has no indeterminate state, so an indeterminate task uses a static half-filled bar until it reports a fraction or clears itself. A call older than the one shown is a surface's that committed after a later call's, and changes nothing.
func setLauncherProgress(bus uintptr, appID string, progress driver.TaskProgress) {
	if progress.Call < launcherProgressCall {
		return
	}
	launcherProgressCall = progress.Call
	if bus == 0 || appID == "" {
		return
	}
	bindLauncherEntry()
	visible := progress.State != driver.TaskProgressNone
	value := progress.BarFraction()
	entries := []uintptr{
		ffi.GVariantNewDictEntry(ffi.GVariantNewString(cstr("progress")), ffi.GVariantNewVariant(ffi.GVariantNewDouble(value))),
		ffi.GVariantNewDictEntry(ffi.GVariantNewString(cstr("progress-visible")), ffi.GVariantNewVariant(ffi.GVariantNewBoolean(boolInt(visible)))),
	}
	t := ffi.GVariantTypeNew(cstr("{sv}"))
	defer ffi.GVariantTypeFree(t)
	args := []uintptr{ffi.GVariantNewString(cstr(launcherEntryURI(appID))), ffi.GVariantNewArray(t, &entries[0], uintptr(len(entries)))}
	params := ffi.GVariantNewTuple(&args[0], uintptr(len(args)))
	var err uintptr
	ffi.GDbusConnectionEmitSignal(bus, nil, cstr(launcherEntryPath(appID)), cstr("com.canonical.Unity.LauncherEntry"), cstr("Update"), params, &err)
	if err != 0 {
		ffi.GErrorFree(err)
	}
}

// launcherEntryURI is the app's desktop entry as LauncherEntry names it.
func launcherEntryURI(appID string) string { return "application://" + appID + ".desktop" }

// launcherEntryPath is the object path the app emits its LauncherEntry signal from: one element per app, of the characters object paths allow.
func launcherEntryPath(appID string) string {
	b := []byte(appID)
	for i, c := range b {
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '_') {
			b[i] = '_'
		}
	}
	return "/com/canonical/unity/launcherentry/" + string(b)
}

var bindLauncherEntryOnce sync.Once

func bindLauncherEntry() {
	bindLauncherEntryOnce.Do(func() {
		bindSym(&ffi.Sym.GVariantNewInt64, glibLib, "g_variant_new_int64")
		bindSym(&ffi.Sym.GDbusConnectionEmitSignal, gioLib, "g_dbus_connection_emit_signal")
	})
}

// notifyQueue runs the server's calls in order, off the main thread.
var notifyQueue = sync.OnceValue(func() *notifyDispatcher {
	return newNotifyDispatcher()
})

// showNotice has the server show n, replacing the one it showed for n's
// ID, and reports whether it did.
func showNotice(bus uintptr, appID string, n driver.Notification) bool {
	notices.mu.Lock()
	replaces := notices.server[n.ID]
	notices.mu.Unlock()
	str := func(s string) uintptr { return ffi.GVariantNewString(cstr(s)) }
	actions := []uintptr{str("default"), str("")}
	hints := []uintptr{ffi.GVariantNewDictEntry(str("desktop-entry"), ffi.GVariantNewVariant(str(appID)))}
	switch {
	case n.Silent:
		hints = append(hints, ffi.GVariantNewDictEntry(str("suppress-sound"), ffi.GVariantNewVariant(ffi.GVariantNewBoolean(1))))
	case n.Sound.File != "":
		// The server plays a file by its absolute path; the app's resources are where asset: paths resolve.
		file := filepath.Join(imageload.ResourceRoot, filepath.FromSlash(n.Sound.File))
		hints = append(hints, ffi.GVariantNewDictEntry(str("sound-file"), ffi.GVariantNewVariant(str(file))))
	case n.Sound.Name != "":
		hints = append(hints, ffi.GVariantNewDictEntry(str("sound-name"), ffi.GVariantNewVariant(str(n.Sound.Name))))
	}
	if !n.Icon.Empty() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		w, h, pix := imagedecode.NotificationRGBA(n.Icon, func(src driver.ImageSource) ([]byte, error) {
			return imageload.Load(ctx, src, nil)
		}, 512)
		cancel()
		if w > 0 && h > 0 && len(pix) >= w*h*4 {
			byteType := ffi.GVariantTypeNew(cstr("y"))
			dataVal := ffi.GVariantNewFixedArray(byteType, unsafe.Pointer(&pix[0]), uintptr(w*h*4), 1)
			runtime.KeepAlive(pix)
			ffi.GVariantTypeFree(byteType)
			imgTuple := []uintptr{
				ffi.GVariantNewInt32(int32(w)),
				ffi.GVariantNewInt32(int32(h)),
				ffi.GVariantNewInt32(int32(w * 4)),
				ffi.GVariantNewBoolean(1),
				ffi.GVariantNewInt32(8),
				ffi.GVariantNewInt32(4),
				dataVal,
			}
			hints = append(hints, ffi.GVariantNewDictEntry(str("image-data"),
				ffi.GVariantNewVariant(ffi.GVariantNewTuple(&imgTuple[0], uintptr(len(imgTuple))))))
		}
	}
	caps := notifyCapabilities()
	var replyAction string
	for _, a := range n.Actions {
		if !caps["actions"] {
			break
		}
		if a.Reply && replyAction == "" && caps["inline-reply"] {
			replyAction = a.ID
			actions = append(actions, str("inline-reply"), str(a.Title))
			if a.ReplyPlaceholder != "" {
				hints = append(hints, ffi.GVariantNewDictEntry(str("x-kde-reply-placeholder-text"), ffi.GVariantNewVariant(str(a.ReplyPlaceholder))))
			}
			continue
		}
		actions = append(actions, str(notifyActionKey+a.ID), str(a.Title))
	}
	reply := dbusCall(bus, notifyName, notifyPath, notifyIface, "Notify",
		str(appID), ffi.GVariantNewUint32(replaces), str(appID), str(n.Title), str(n.Body),
		ffi.GVariantNewArray(0, &actions[0], uintptr(len(actions))),
		ffi.GVariantNewArray(0, &hints[0], uintptr(len(hints))),
		ffi.GVariantNewInt32(-1))
	if reply == 0 {
		return false
	}
	child := ffi.GVariantGetChildValue(reply, 0)
	id := ffi.GVariantGetUint32(child)
	ffi.GVariantUnref(child)
	ffi.GVariantUnref(reply)
	notices.mu.Lock()
	delete(notices.app, replaces)
	delete(notices.reply, replaces)
	notices.server[n.ID], notices.app[id] = id, n.ID
	if replyAction != "" {
		notices.reply[id] = replyAction
	}
	notices.mu.Unlock()
	return true
}

// noticeOf returns the app's ID of the server's notification a signal's
// parameters name first, "" when the app did not show it.
func noticeOf(params uintptr) (uint32, string) {
	child := ffi.GVariantGetChildValue(params, 0)
	id := ffi.GVariantGetUint32(child)
	ffi.GVariantUnref(child)
	notices.mu.Lock()
	defer notices.mu.Unlock()
	return id, notices.app[id]
}

// notificationActionCallback hears ActionInvoked: the default action is a press, which brings the window to the front, and another the choice of one of the notification's actions, which leaves it where it is.
func notificationActionCallback(conn, sender, path, iface, signal, params, data uintptr) {
	key := variantString(params, 1)
	if key == "default" {
		if w, appID := takeNotice(params); w != nil {
			ffi.GtkWindowPresent(w.win)
			w.engine.Dispatch(driver.Event{Kind: driver.EventNotificationPress, Text: appID})
		}
	} else if action, ok := strings.CutPrefix(key, notifyActionKey); ok {
		if w, appID := takeNotice(params); w != nil {
			w.engine.Dispatch(driver.Event{Kind: driver.EventNotificationPress, Text: appID, Data: &driver.NotificationResponse{ActionID: action}})
		}
	}
}

// notificationRepliedCallback hears NotificationReplied, the text the user sent from the notification's inline reply.
func notificationRepliedCallback(conn, sender, path, iface, signal, params, data uintptr) {
	id, _ := noticeOf(params)
	notices.mu.Lock()
	action := notices.reply[id]
	notices.mu.Unlock()
	if action == "" {
		return
	}
	if w, appID := takeNotice(params); w != nil {
		w.engine.Dispatch(driver.Event{Kind: driver.EventNotificationPress, Text: appID, Data: &driver.NotificationResponse{ActionID: action, Text: variantString(params, 1)}})
	}
}

// takeNotice forgets the app's notification a signal's parameters name first, which the user acted on, and returns the window whose engine hears it, nil when the app did not show it or no window listens.
func takeNotice(params uintptr) (*window, string) {
	id, appID := noticeOf(params)
	if appID == "" {
		return nil, ""
	}
	notices.mu.Lock()
	w := notices.window
	delete(notices.server, appID)
	delete(notices.app, id)
	delete(notices.reply, id)
	notices.mu.Unlock()
	if w == nil || w.closing.Load() || w.engine == nil {
		return nil, ""
	}
	return w, appID
}

// notificationClosedCallback hears NotificationClosed and forgets the
// notification.
func notificationClosedCallback(conn, sender, path, iface, signal, params, data uintptr) {
	id, appID := noticeOf(params)
	if appID == "" {
		return
	}
	notices.mu.Lock()
	if notices.server[appID] == id {
		delete(notices.server, appID)
	}
	delete(notices.app, id)
	delete(notices.reply, id)
	notices.mu.Unlock()
}
