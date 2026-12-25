//go:build windows

package windows

import (
	"context"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	iidToastHistory2     = parseGUID("3bc3d253-2f31-4092-9129-8ad5abf067da")
	iidToastNotification = parseGUID("997e2675-059e-4e60-8b06-1760917c8b80")
	iidXmlNodeSerializer = parseGUID("5cc5b382-e6dd-4991-abef-06d8d2e7bd0c")
)

const (
	toastHistoryClearID       = 12
	toastHistory2GetHistoryID = 7
	toastGetContent           = 6
	xmlSerializerGetXml       = 6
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

type toastHistoryEntry struct {
	group, tag, xml string
}

func toastHistoryEntries(aumidText string) ([]toastHistoryEntry, bool) {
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
	out := make([]toastHistoryEntry, 0, size)
	for i := range size {
		var toast *comObject
		if failed(list.call(vectorViewGetAt, uintptr(i), uintptr(unsafe.Pointer(&toast)))) || toast == nil {
			continue
		}
		var entry toastHistoryEntry
		if t2 := toast.query(&iidToastNotification2); t2 != nil {
			var tag, group uintptr
			if !failed(t2.call(toast2GetTag, uintptr(unsafe.Pointer(&tag)))) && !failed(t2.call(toast2GetGroup, uintptr(unsafe.Pointer(&group)))) {
				entry.group = hstringText(group)
				entry.tag = hstringText(tag)
			}
			deleteHString(tag)
			deleteHString(group)
			t2.release()
		}
		if t1 := toast.query(&iidToastNotification); t1 != nil {
			var doc *comObject
			if !failed(t1.call(toastGetContent, uintptr(unsafe.Pointer(&doc)))) && doc != nil {
				if ser := doc.query(&iidXmlNodeSerializer); ser != nil {
					var raw uintptr
					if !failed(ser.call(xmlSerializerGetXml, uintptr(unsafe.Pointer(&raw)))) {
						entry.xml = hstringText(raw)
					}
					deleteHString(raw)
					ser.release()
				}
				doc.release()
			}
			t1.release()
		}
		toast.release()
		out = append(out, entry)
	}
	return out, true
}

func TestToastPicturesDeliverImmediateAndScheduled(t *testing.T) {
	defer apartmentThread()()
	if isPackagedApp() {
		t.Skip("unpackaged-only native delivery check")
	}
	if sessionID, ok := currentWindowsSessionID(); ok && sessionID == 0 {
		t.Skip("Session 0 has no interactive desktop notification service")
	}

	aumid := fmt.Sprintf("dev.nsgo.test.pic5195.%d.%d", os.Getpid(), time.Now().UnixNano())
	if !registerAUMID(aumid, "NSGo Pictures Test") {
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

	prevPackaged, prevAUMID, prevPrimeFailed := toasts.packaged, toasts.aumid, toasts.primeFailed
	toasts.packaged, toasts.aumid, toasts.primeFailed = false, aumid, ""
	defer func() {
		toasts.packaged, toasts.aumid, toasts.primeFailed = prevPackaged, prevAUMID, prevPrimeFailed
	}()

	stageDir := t.TempDir()
	iconPix := image.NewRGBA(image.Rect(0, 0, 32, 32))
	imgPix := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for y := range 32 {
		for x := range 32 {
			iconPix.SetRGBA(x, y, color.RGBA{R: 16, G: 185, B: 129, A: 255})
		}
		for x := range 64 {
			imgPix.SetRGBA(x, y, color.RGBA{R: 37, G: 99, B: 235, A: 255})
		}
	}
	ctx := context.Background()
	stagedIcon := stagedToastImage(ctx, stageDir, driver.ImageSource{Pixels: iconPix})
	stagedImage := stagedToastImage(ctx, stageDir, driver.ImageSource{Pixels: imgPix})
	if stagedIcon.URI == "" || stagedImage.URI == "" {
		t.Fatalf("staged URIs empty: icon=%q image=%q", stagedIcon.URI, stagedImage.URI)
	}

	// 1. Immediate toast carrying both Icon (appLogoOverride) and Image (inline).
	const immID = "pic-imm"
	imm := driver.Notification{
		ID:     immID,
		Title:  "NSGo immediate pictures",
		Body:   "Icon and Image",
		Icon:   stagedIcon,
		Image:  stagedImage,
		Silent: true,
	}
	doc := toastDocument(imm, toastLaunch(immID))
	factory := activationFactory("Windows.UI.Notifications.ToastNotification", &iidToastFactory)
	if doc == nil || factory == nil {
		doc.release()
		factory.release()
		t.Fatal("failed to construct immediate toast document/factory")
	}
	var toast *comObject
	hr = factory.call(toastFactoryCreate, doc.ptr(), uintptr(unsafe.Pointer(&toast)))
	factory.release()
	doc.release()
	if failed(hr) || toast == nil {
		t.Fatal(hresultError("create immediate toast", hr))
	}
	if !setToastIdentity(toast, &iidToastNotification2, immID) {
		toast.release()
		t.Fatal("setToastIdentity failed for immediate toast")
	}
	if hr := notifier.call(toastNotifierShow, toast.ptr()); failed(hr) {
		toast.release()
		t.Fatal(hresultError("show immediate toast", hr))
	}
	toast.release()

	// 2. Scheduled toast carrying both Icon and Image.
	const schedID = "pic-sched"
	if _, ok := scheduleToastOnce(notifier, driver.Notification{
		ID:     schedID,
		Title:  "NSGo scheduled pictures",
		Body:   "Icon and Image",
		Icon:   stagedIcon,
		Image:  stagedImage,
		At:     time.Now().Add(3 * time.Second),
		Silent: true,
	}); !ok {
		t.Fatal("scheduleToastOnce failed")
	}

	immTag, immGroup := toastIdentity(immID)
	schedTag, schedGroup := toastIdentity(schedID)
	want := map[[2]string]string{}
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		entries, ok := toastHistoryEntries(aumid)
		if ok {
			for _, e := range entries {
				key := [2]string{e.group, e.tag}
				if key == [2]string{immGroup, immTag} || key == [2]string{schedGroup, schedTag} {
					want[key] = e.xml
				}
			}
			if len(want) == 2 {
				break
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	if len(want) != 2 {
		t.Fatalf("delivered %d/2 toasts in Action Center history (got keys=%v)", len(want), want)
	}

	for _, tc := range []struct {
		name string
		key  [2]string
	}{
		{"immediate", [2]string{immGroup, immTag}},
		{"scheduled", [2]string{schedGroup, schedTag}},
	} {
		var parsed struct {
			Images []struct {
				Placement string `xml:"placement,attr"`
				Src       string `xml:"src,attr"`
			} `xml:"visual>binding>image"`
		}
		rawXML := want[tc.key]
		if err := xml.Unmarshal([]byte(rawXML), &parsed); err != nil {
			t.Fatalf("%s delivered toast XML parse failed (%q): %v", tc.name, rawXML, err)
		}
		if len(parsed.Images) != 2 ||
			parsed.Images[0].Placement != "appLogoOverride" || parsed.Images[0].Src != stagedIcon.URI ||
			parsed.Images[1].Placement != "" || parsed.Images[1].Src != stagedImage.URI {
			t.Errorf("%s delivered toast images = %+v, want appLogoOverride %q then inline %q (xml=%s)",
				tc.name, parsed.Images, stagedIcon.URI, stagedImage.URI, rawXML)
		}
	}
}
