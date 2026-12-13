//go:build windows

package windows

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var iidToastHistory2 = parseGUID("3bc3d253-2f31-4092-9129-8ad5abf067da")

const (
	toastHistoryClearID       = 12
	toastHistory2GetHistoryID = 7
	toast2GetTag              = 7
	toast2GetGroup            = 9
)

// Check the native Tag/Group setters without displaying or scheduling a toast.
func TestToastIdentityUsesAcceptedNativeTags(t *testing.T) {
	defer apartmentThread()()
	for _, scheduled := range []bool{false, true} {
		for _, id := range []string{"chat:42 ", strings.Repeat("long-id:", 40), strings.Repeat("🦊", 9)} {
			n := driver.Notification{ID: id, Title: "NSGo identity test"}
			launch := toastLaunch(id)
			doc := toastDocument(n, launch)
			if doc == nil {
				t.Fatal("cannot create toast XML")
			}
			name, factoryIID, identityIID := "Windows.UI.Notifications.ToastNotification", &iidToastFactory, &iidToastNotification2
			if scheduled {
				name, factoryIID, identityIID = "Windows.UI.Notifications.ScheduledToastNotification", &iidScheduledToasts, &iidScheduledToast2
			}
			factory := activationFactory(name, factoryIID)
			if factory == nil {
				doc.release()
				t.Fatal("toast factory unavailable")
			}
			var toast *comObject
			args := []uintptr{doc.ptr()}
			if scheduled {
				ticks := uint64(time.Now().Add(time.Minute).UnixNano()/100 + 116444736000000000)
				args = append(args, u64Args(ticks)...)
			}
			hr := factory.call(toastFactoryCreate, append(args, uintptr(unsafe.Pointer(&toast)))...)
			factory.release()
			doc.release()
			if failed(hr) {
				t.Fatal(hresultError("create toast", hr))
			}
			if !setToastIdentity(toast, identityIID, id) {
				toast.release()
				t.Fatalf("native identity rejected %q (scheduled=%v)", id, scheduled)
			}
			identity := toast.query(identityIID)
			var tag, group uintptr
			tagHR := identity.call(toast2GetTag, uintptr(unsafe.Pointer(&tag)))
			groupHR := identity.call(toast2GetGroup, uintptr(unsafe.Pointer(&group)))
			wantTag, wantGroup := toastIdentity(id)
			if failed(tagHR) || failed(groupHR) || hstringText(tag) != wantTag || hstringText(group) != wantGroup {
				t.Errorf("native identity = %q/%q, want %q/%q", hstringText(tag), hstringText(group), wantTag, wantGroup)
			}
			deleteHString(tag)
			deleteHString(group)
			identity.release()
			toast.release()
		}
	}
}

func toastHistoryIdentities(aumidText string) ([][2]string, bool) {
	statics := activationFactory("Windows.UI.Notifications.ToastNotificationManager", &iidToastManagerStatics2)
	if statics == nil {
		return nil, false
	}
	defer statics.release()
	var history *comObject
	if failed(statics.call(toastStatics2History, uintptr(unsafe.Pointer(&history)))) || history == nil {
		return nil, false
	}
	defer history.release()
	history2 := history.query(&iidToastHistory2)
	if history2 == nil {
		return nil, false
	}
	defer history2.release()
	aumid := hstring(aumidText)
	defer deleteHString(aumid)
	var list *comObject
	if failed(history2.call(toastHistory2GetHistoryID, aumid, uintptr(unsafe.Pointer(&list)))) || list == nil {
		return nil, false
	}
	defer list.release()
	var size uint32
	if failed(list.call(vectorViewSize, uintptr(unsafe.Pointer(&size)))) {
		return nil, false
	}
	out := make([][2]string, 0, size)
	for i := range size {
		var toast *comObject
		if failed(list.call(vectorViewGetAt, uintptr(i), uintptr(unsafe.Pointer(&toast)))) || toast == nil {
			continue
		}
		if t2 := toast.query(&iidToastNotification2); t2 != nil {
			var tag, group uintptr
			if !failed(t2.call(toast2GetTag, uintptr(unsafe.Pointer(&tag)))) && !failed(t2.call(toast2GetGroup, uintptr(unsafe.Pointer(&group)))) {
				out = append(out, [2]string{hstringText(group), hstringText(tag)})
			}
			deleteHString(tag)
			deleteHString(group)
			t2.release()
		}
		toast.release()
	}
	return out, true
}

func clearToastHistoryForAUMID(aumidText string) {
	statics := activationFactory("Windows.UI.Notifications.ToastNotificationManager", &iidToastManagerStatics2)
	if statics == nil {
		return
	}
	defer statics.release()
	var history *comObject
	if failed(statics.call(toastStatics2History, uintptr(unsafe.Pointer(&history)))) || history == nil {
		return
	}
	defer history.release()
	aumid := hstring(aumidText)
	defer deleteHString(aumid)
	history.call(toastHistoryClearID, aumid)
}

func currentWindowsSessionID() (uint32, bool) {
	var sessionID uint32
	r, _, _ := kernel32.NewProc("ProcessIdToSessionId").Call(uintptr(os.Getpid()), uintptr(unsafe.Pointer(&sessionID)))
	return sessionID, r != 0
}

func TestToastFirstScheduledDeliversForFreshUnpackagedAUMID(t *testing.T) {
	defer apartmentThread()()
	if isPackagedApp() {
		t.Skip("unpackaged-only regression")
	}
	if sessionID, ok := currentWindowsSessionID(); ok && sessionID == 0 {
		t.Skip("Session 0 has no interactive desktop notification service")
	}

	aumid := fmt.Sprintf("dev.nsgo.test.firstsched.%d.%d", os.Getpid(), time.Now().UnixNano())
	if !registerAUMID(aumid, "NSGo First Scheduled Test") {
		t.Fatalf("registerAUMID(%q) failed", aumid)
	}
	defer func() {
		clearToastHistoryForAUMID(aumid)
		deleteUserRegistryTree(`Software\Classes\AppUserModelId\` + aumid)
		deleteUserRegistryTree(`Software\Microsoft\Windows\CurrentVersion\Notifications\Settings\` + aumid)
	}()

	statics := activationFactory("Windows.UI.Notifications.ToastNotificationManager", &iidToastManagerStatics)
	if statics == nil {
		t.Skip("ToastNotificationManager activation factory unavailable")
	}
	defer statics.release()
	idStr := hstring(aumid)
	var notifier *comObject
	hr := statics.call(toastStaticsCreateNotifierWithID, idStr, uintptr(unsafe.Pointer(&notifier)))
	deleteHString(idStr)
	if failed(hr) || notifier == nil {
		t.Skipf("CreateToastNotifier(%s) unavailable in this session: %v", aumid, hresultError("CreateToastNotifier", hr))
	}
	defer func() {
		unscheduleToast(notifier, "")
		notifier.release()
	}()

	var initialSetting int32
	initialHR := notifier.call(toastNotifierSetting, uintptr(unsafe.Pointer(&initialSetting)))
	if !failed(initialHR) && initialSetting != 0 {
		t.Skipf("notifications disabled in this session (setting=%d)", initialSetting)
	}
	if !needsToastHandlerPrime(initialHR) {
		t.Fatalf("fresh AUMID %s expected ERROR_NOT_FOUND from get_Setting, got hr=%#x setting=%d", aumid, uint32(initialHR), initialSetting)
	}

	prevPackaged, prevAUMID, prevPrimeFailed := toasts.packaged, toasts.aumid, toasts.primeFailed
	toasts.packaged, toasts.aumid, toasts.primeFailed = false, aumid, ""
	defer func() {
		toasts.packaged, toasts.aumid, toasts.primeFailed = prevPackaged, prevAUMID, prevPrimeFailed
	}()

	const notifID = "first-sched"
	due := time.Now().Add(3 * time.Second)
	_, ok := scheduleToastOnce(notifier, driver.Notification{
		ID:     notifID,
		Title:  "NSGo first scheduled",
		Body:   "Unpackaged first delivery regression",
		At:     due,
		Silent: true,
	})
	if !ok {
		t.Fatal("scheduleToastOnce returned false")
	}

	var afterSetting int32
	afterHR := notifier.call(toastNotifierSetting, uintptr(unsafe.Pointer(&afterSetting)))
	if failed(afterHR) {
		t.Fatalf("WPN handler was not provisioned by scheduleToastOnce (get_Setting=%#x)", uint32(afterHR))
	}
	if afterSetting != 0 {
		t.Skipf("notifications disabled in this session (setting=%d)", afterSetting)
	}

	if entries, ok := toastHistoryIdentities(aumid); !ok {
		t.Fatal("GetHistory failed after scheduling")
	} else if len(entries) != 0 {
		t.Fatalf("silent primer left unexpected history entries: %v", entries)
	}

	wantTag, wantGroup := toastIdentity(notifID)
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		entries, ok := toastHistoryIdentities(aumid)
		if ok {
			for _, e := range entries {
				if e[0] == wantGroup && e[1] == wantTag {
					return
				}
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	entries, _ := toastHistoryIdentities(aumid)
	t.Fatalf("first scheduled toast %s/%s for unpackaged AUMID %s never arrived in Action Center history (entries=%v)", wantGroup, wantTag, aumid, entries)
}
