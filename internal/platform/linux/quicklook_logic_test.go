//go:build linux && !android

package linux

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

func TestQuickLookProtocolsAreIntrospected(t *testing.T) {
	for _, tc := range []struct {
		iface, sig string
		ok         bool
	}{
		{previewV2, "ssbs", true},
		{previewV2, "ssb", true},
		{previewName, "sib", true},
		{previewName, "sub", true},
		{previewV2, "sub", false},
		{previewName, "ssb", false},
		{previewV2, "ss", false},
		{"other", "ssbs", false},
	} {
		t.Run(tc.iface+"/"+tc.sig, func(t *testing.T) {
			args := ""
			for _, typ := range tc.sig {
				args += fmt.Sprintf(`<arg type="%c" direction="in"/>`, typ)
			}
			extra := `<method name="Close"/>`
			if tc.iface == previewV2 {
				extra += `<property name="ParentHandle" type="s"/><property name="Visible" type="b"/><signal name="SelectionEvent"><arg type="u"/></signal>`
			}
			data := fmt.Sprintf(`<node><interface name="%s"><method name="ShowFile">%s</method>%s</interface></node>`, tc.iface, args, extra)
			p, ok := previewProtocolOf(data)
			if ok != tc.ok {
				t.Fatalf("ok = %v, want %v (protocol=%+v)", ok, tc.ok, p)
			}
			if !ok {
				return
			}
			wantParent := tc.iface == previewV2
			wantSel := ""
			if tc.iface == previewV2 {
				wantSel = "SelectionEvent"
			}
			if p.iface != tc.iface || p.signature != tc.sig || p.closeMethod != "Close" || p.parentProp != wantParent || p.visibleProp != wantParent || p.selectionSig != wantSel {
				t.Fatalf("protocol = %+v", p)
			}
		})
	}
	if _, ok := previewProtocolOf("not XML"); ok {
		t.Fatal("an invalid introspection reply accepted")
	}

	// Legacy GNOME Sushi 3.34-44: NautilusPreviewer2 with Visible + SelectionEvent(q) + Close, without ParentHandle.
	legacyV2XML := `<node>
		<interface name="org.gnome.NautilusPreviewer2">
			<method name="ShowFile">
				<arg type="s" direction="in"/>
				<arg type="s" direction="in"/>
				<arg type="b" direction="in"/>
			</method>
			<method name="Close"/>
			<property name="Visible" type="b" access="read"/>
			<signal name="SelectionEvent"><arg type="q"/></signal>
		</interface>
	</node>`
	p, ok := previewProtocolForService(previewServiceSushi, legacyV2XML)
	if !ok || p.iface != previewV2 || p.signature != "ssb" || p.parentProp || !p.visibleProp || p.closeMethod != "Close" || p.selectionSig != "SelectionEvent" {
		t.Fatalf("legacy Sushi v2 protocol = %+v, %v", p, ok)
	}

	// KDE org.kde.DolphinPreviewer (system/dolphin!1470).
	dolphinXML := `<node>
		<interface name="org.kde.DolphinPreviewer">
			<method name="ShowFile">
				<arg name="uri" type="s" direction="in"/>
				<arg name="windowHandle" type="s" direction="in"/>
				<arg name="closeIfAlreadyShown" type="b" direction="in"/>
				<arg name="activationToken" type="s" direction="in"/>
			</method>
			<method name="Close"/>
			<property name="Visible" type="b" access="read"/>
			<signal name="visibilityChanged"><arg name="visible" type="b"/></signal>
			<signal name="SelectionEvent"><arg name="direction" type="u"/></signal>
		</interface>
	</node>`
	dp, ok := previewProtocolForService(previewServiceDolphin, dolphinXML)
	if !ok || dp.iface != dolphinPreviewName || dp.signature != "ssbs" || dp.closeMethod != "Close" || !dp.visibleProp || !dp.visibleSig || dp.selectionSig != "SelectionEvent" {
		t.Fatalf("DolphinPreviewer protocol = %+v, %v", dp, ok)
	}

	// KDE org.kde.kiview Sushi-style API (danagost/Kiview!65).
	kiviewShowXML := `<node>
		<interface name="org.kde.kiview">
			<method name="showFile">
				<arg type="as" direction="in"/>
				<arg type="s" direction="in"/>
				<arg type="b" direction="in"/>
			</method>
			<method name="closePreview"/>
			<property name="visible" type="b" access="readwrite"/>
			<signal name="visibilityChanged"><arg type="b"/></signal>
		</interface>
	</node>`
	kp, ok := previewProtocolForService(previewServiceKiview, kiviewShowXML)
	if !ok || kp.iface != kiviewPreviewName || kp.showMethod != "showFile" || kp.signature != "assb" || kp.closeMethod != "closePreview" || !kp.visibleProp || !kp.visibleSig {
		t.Fatalf("Kiview showFile protocol = %+v, %v", kp, ok)
	}

	// KDE org.kde.kiview shipping setFileContext API (danagost/Kiview master).
	kiviewContextXML := `<node>
		<interface name="org.kde.kiview">
			<method name="setFileContext">
				<arg type="s" direction="out"/>
				<arg type="s" direction="in"/>
				<arg type="s" direction="in"/>
				<arg type="as" direction="in"/>
				<arg type="s" direction="in"/>
			</method>
			<signal name="keyPressesForwarded">
				<arg type="i"/>
				<arg type="i"/>
			</signal>
		</interface>
	</node>`
	kc, ok := previewProtocolForService(previewServiceKiview, kiviewContextXML)
	if !ok || kc.iface != kiviewPreviewName || kc.showMethod != "setFileContext" || kc.signature != "ssass" || kc.closeMethod != "" || kc.selectionSig != "keyPressesForwarded" {
		t.Fatalf("Kiview setFileContext protocol = %+v, %v", kc, ok)
	}
}

func TestQuickLookServiceSelection(t *testing.T) {
	all := []string{previewName, dolphinPreviewName, kiviewPreviewName, "org.freedesktop.FileManager1"}

	kde := selectPreviewServices(nil, all, "KDE")
	wantKDE := []previewService{previewServiceDolphin, previewServiceKiview, previewServiceSushi}
	if !slices.Equal(kde, wantKDE) {
		t.Fatalf("KDE activatable order = %+v, want %+v", kde, wantKDE)
	}

	gnome := selectPreviewServices(nil, all, "ubuntu:GNOME")
	wantGNOME := []previewService{previewServiceSushi, previewServiceDolphin, previewServiceKiview}
	if !slices.Equal(gnome, wantGNOME) {
		t.Fatalf("GNOME activatable order = %+v, want %+v", gnome, wantGNOME)
	}

	// Already-running services are preferred over activatable-only services.
	runningKiview := selectPreviewServices([]string{kiviewPreviewName}, []string{previewName, dolphinPreviewName, kiviewPreviewName}, "KDE")
	wantRunning := []previewService{previewServiceKiview, previewServiceDolphin, previewServiceSushi}
	if !slices.Equal(runningKiview, wantRunning) {
		t.Fatalf("running Kiview order = %+v, want %+v", runningKiview, wantRunning)
	}

	// Cross-desktop fallback: KDE with only Sushi, GNOME with only Kiview.
	if got := selectPreviewServices(nil, []string{previewName}, "plasma"); !slices.Equal(got, []previewService{previewServiceSushi}) {
		t.Fatalf("KDE fallback to Sushi = %+v", got)
	}
	if got := selectPreviewServices(nil, []string{kiviewPreviewName}, "GNOME"); !slices.Equal(got, []previewService{previewServiceKiview}) {
		t.Fatalf("GNOME fallback to Kiview = %+v", got)
	}
	if got := selectPreviewServices([]string{"org.freedesktop.FileManager1"}, nil, "KDE"); len(got) != 0 {
		t.Fatalf("FileManager1 alone must not count as a previewer: %+v", got)
	}
}

func TestQuickLookShowCallFormatting(t *testing.T) {
	paths := []string{"/tmp/dir/first #日本.png", "/tmp/dir/second.png"}

	// Legacy Sushi v1 (sib) parses X11 hex handle and zeroes Wayland/invalid handles.
	v1Proto := previewProtocol{service: previewServiceSushi, iface: previewName, showMethod: "ShowFile", signature: "sib", closeMethod: "Close"}
	call, ok := buildPreviewShowCall(v1Proto, paths, 0, "x11:1a2b", "")
	if !ok || call.xid != 0x1a2b || call.uri != previewFileURI(paths[0]) || call.toggle {
		t.Fatalf("Sushi v1 X11 call = %+v, %v", call, ok)
	}
	call, ok = buildPreviewShowCall(v1Proto, paths, 0, "wayland:abc", "")
	if !ok || call.xid != 0 {
		t.Fatalf("Sushi v1 Wayland call should pass xid=0, got %+v, %v", call, ok)
	}

	// KDE DolphinPreviewer preserves XDG portal handles and file URIs.
	dolphinProto := previewProtocol{service: previewServiceDolphin, iface: dolphinPreviewName, showMethod: "ShowFile", signature: "ssbs", closeMethod: "Close"}
	call, ok = buildPreviewShowCall(dolphinProto, paths, 1, "wayland:tok-1", "")
	if !ok || call.uri != previewFileURI(paths[1]) || call.parent != "wayland:tok-1" || call.toggle || call.token != "" {
		t.Fatalf("DolphinPreviewer call = %+v, %v", call, ok)
	}

	// KDE Kiview showFile(assb) formats parent for KWindowSystem::setMainWindow.
	kiviewShowProto := previewProtocol{service: previewServiceKiview, iface: kiviewPreviewName, showMethod: "showFile", signature: "assb", closeMethod: "closePreview"}
	call, ok = buildPreviewShowCall(kiviewShowProto, paths, 0, "wayland:xdg-handle-1", "")
	if !ok || call.parent != "xdg-handle-1" || !slices.Equal(call.files, []string{previewFileURI(paths[0]), previewFileURI(paths[1])}) || call.toggle {
		t.Fatalf("Kiview showFile index=0 call = %+v, %v", call, ok)
	}
	call, ok = buildPreviewShowCall(kiviewShowProto, paths, 1, "x11:2a00004", "")
	if !ok || call.parent != "0x2a00004" || !slices.Equal(call.files, []string{previewFileURI(paths[1])}) {
		t.Fatalf("Kiview showFile index=1 call = %+v, %v", call, ok)
	}

	// KDE Kiview setFileContext(ssass) sends local paths, rootDir, and appKey.
	kiviewCtxProto := previewProtocol{service: previewServiceKiview, iface: kiviewPreviewName, showMethod: "setFileContext", signature: "ssass", selectionSig: "keyPressesForwarded"}
	call, ok = buildPreviewShowCall(kiviewCtxProto, paths, 1, "x11:1", "nsgo:42:7")
	if !ok || call.appKey != "nsgo:42:7" || call.rootDir != "/tmp/dir" || !slices.Equal(call.files, paths) || call.selectedFile != paths[1] {
		t.Fatalf("Kiview setFileContext call = %+v, %v", call, ok)
	}
}

func TestQuickLookSelectionAndFileURI(t *testing.T) {
	for _, tc := range []struct {
		index, count int
		direction    uint32
		next         int
		changed      bool
	}{
		{1, 3, 2, 0, true},
		{1, 3, 4, 0, true},
		{1, 3, 3, 2, true},
		{1, 3, 5, 2, true},
		{0, 3, 4, 0, false},
		{2, 3, 5, 2, false},
		{1, 3, 0, 1, false},
		{0, 0, 5, 0, false},
	} {
		if next, changed := previewSelection(tc.index, tc.count, tc.direction); next != tc.next || changed != tc.changed {
			t.Errorf("selection %+v = %d, %v", tc, next, changed)
		}
	}
	for _, tc := range []struct {
		index, count int
		key, mods    int32
		next         int
		changed      bool
	}{
		{1, 3, qtKeyLeft, 0, 0, true},
		{1, 3, qtKeyUp, 0, 0, true},
		{1, 3, qtKeyRight, 0, 2, true},
		{1, 3, qtKeyDown, 0, 2, true},
		{0, 3, qtKeyLeft, 0, 0, false},
		{2, 3, qtKeyRight, 0, 2, false},
		{1, 3, qtKeyRight, 0x04000000, 1, false}, // Ctrl modifier ignored
		{1, 3, 0x20, 0, 1, false},                // Space ignored
	} {
		if next, changed := previewQtKeySelection(tc.index, tc.count, tc.key, tc.mods); next != tc.next || changed != tc.changed {
			t.Errorf("qt selection %+v = %d, %v", tc, next, changed)
		}
	}
	if got := previewFileURI("/tmp/a #? 日本語.png"); got != "file:///tmp/a%20%23%3F%20%E6%97%A5%E6%9C%AC%E8%AA%9E.png" {
		t.Fatalf("preview URI = %q", got)
	}
}

func TestQuickLookTrackerLegacySushiAndOwnership(t *testing.T) {
	paths := []string{"/tmp/a.png", "/tmp/b.png", "/tmp/c.png"}
	showComplete := func(tr *previewTracker, proto previewProtocol, owner string) {
		t.Helper()
		step := tr.nextWork()
		if step.action != previewWorkShow {
			t.Fatalf("action = %v, want show", step.action)
		}
		snap, ok := tr.prepareShow(step.session, step.revision, proto, owner)
		if !ok {
			t.Fatal("prepareShow returned false")
		}
		tr.finishShow(step.session, proto, owner, step.parent, step.appKey, snap, nil)
	}

	t.Run("legacy-sushi-v2-without-parent-handle", func(t *testing.T) {
		var tr previewTracker
		proto := previewProtocol{
			service:      previewServiceSushi,
			iface:        previewV2,
			showMethod:   "ShowFile",
			signature:    "ssb",
			closeMethod:  "Close",
			visibleProp:  true,
			selectionSig: "SelectionEvent",
		}
		tr.request(1, "x11:100", "", paths, 1)
		showComplete(&tr, proto, ":1.40")

		// Arrow navigation works even without ParentHandle.
		if !tr.onSelectionEvent(previewV2, 4) || tr.active.index != 0 {
			t.Fatalf("legacy v2 SelectionEvent did not navigate: active=%+v", tr.active)
		}
		showComplete(&tr, proto, ":1.40")

		// User closing Sushi drops ownership so a subsequent foreign open is ignored.
		f := false
		tr.onPropertiesChanged(previewV2, nil, false, &f, false, nil, false)
		trTrue := true
		tr.onPropertiesChanged(previewV2, nil, false, &trTrue, false, nil, false)
		if tr.onSelectionEvent(previewV2, 5) {
			t.Fatal("SelectionEvent attributed after user closed our preview")
		}
		if done := tr.closeOwner(1); done != nil {
			t.Fatal("closeOwner must not close a panel opened after ours was dismissed")
		}

		// Reopening and closing the owner window closes the legacy v2 panel.
		tr.request(1, "x11:100", "", paths, 0)
		showComplete(&tr, proto, ":1.40")
		done := tr.closeOwner(1)
		if done == nil {
			t.Fatal("closeOwner did not queue Close for owned legacy v2 preview")
		}
		step := tr.nextWork()
		if step.action != previewWorkClose || step.closeProtocol.iface != previewV2 || step.closeProtocol.closeMethod != "Close" {
			t.Fatalf("close step = %+v", step)
		}
		tr.finishCloseIfMatch(step.closeDone)
		select {
		case <-done:
		default:
			t.Fatal("closeDone was not closed")
		}
	})

	t.Run("legacy-sushi-v1-close-and-exit", func(t *testing.T) {
		var tr previewTracker
		proto := previewProtocol{
			service:     previewServiceSushi,
			iface:       previewName,
			showMethod:  "ShowFile",
			signature:   "sib",
			closeMethod: "Close",
		}
		tr.request(1, "x11:200", "", paths, 0)
		showComplete(&tr, proto, ":1.41")

		// While the same v1 process owns the name, owner close calls org.gnome.NautilusPreviewer.Close.
		done := tr.closeOwner(1)
		if done == nil {
			t.Fatal("closeOwner did not queue Close for live v1 preview")
		}
		step := tr.nextWork()
		if step.action != previewWorkClose || step.closeProtocol.iface != previewName || step.closeProtocol.closeMethod != "Close" {
			t.Fatalf("v1 close step = %+v", step)
		}
		tr.finishCloseIfMatch(step.closeDone)

		// If the v1 service already exited, closeOwner never reactivates it.
		tr.request(1, "x11:200", "", paths, 0)
		showComplete(&tr, proto, ":1.42")
		tr.onNameOwnerChanged(previewName, ":1.42", "")
		if done := tr.closeOwner(1); done != nil {
			t.Fatal("closeOwner must not reactivate an exited v1 previewer")
		}
	})

	t.Run("unparented-wayland-and-takeover", func(t *testing.T) {
		var tr previewTracker
		proto := previewProtocol{
			service:      previewServiceSushi,
			iface:        previewV2,
			showMethod:   "ShowFile",
			signature:    "ssbs",
			closeMethod:  "Close",
			parentProp:   true,
			visibleProp:  true,
			selectionSig: "SelectionEvent",
		}
		tr.request(1, "", "", paths, 0)
		showComplete(&tr, proto, ":1.50")

		if !tr.onSelectionEvent(previewV2, 5) || tr.active.index != 1 {
			t.Fatalf("unparented Wayland SelectionEvent failed: active=%+v", tr.active)
		}
		showComplete(&tr, proto, ":1.50")

		// A parented foreign app taking over changes ParentHandle and drops our ownership.
		foreign := "wayland:foreign-toplevel"
		tr.onPropertiesChanged(previewV2, &foreign, false, nil, false, nil, false)
		if tr.onSelectionEvent(previewV2, 5) {
			t.Fatal("SelectionEvent attributed after foreign takeover")
		}
		if done := tr.closeOwner(1); done != nil {
			t.Fatal("closeOwner must not close another app's preview")
		}
	})

	t.Run("cold-start-owner-signal-race-and-replacement", func(t *testing.T) {
		var tr previewTracker
		proto := previewProtocol{
			service:      previewServiceSushi,
			iface:        previewV2,
			showMethod:   "ShowFile",
			signature:    "ssbs",
			closeMethod:  "Close",
			parentProp:   true,
			visibleProp:  true,
			selectionSig: "SelectionEvent",
		}
		tr.request(1, "x11:300", "", paths, 0)
		showComplete(&tr, proto, ":1.99")

		// Delayed cold-start NameOwnerChanged("", ":1.99") must NOT wipe our live state.
		tr.onNameOwnerChanged(previewName, "", ":1.99")
		if !tr.sessionOwned(tr.active) {
			t.Fatal("cold-start NameOwnerChanged for our own instance wiped ownership")
		}
		if !tr.cachedValid {
			t.Fatal("cold-start NameOwnerChanged invalidated our own protocol cache")
		}

		// Service replacement to a new bus owner clears state and protocol cache.
		tr.onNameOwnerChanged(previewName, ":1.99", ":1.100")
		if tr.sessionOwned(tr.active) || tr.cachedValid {
			t.Fatal("service replacement did not clear ownership and cache")
		}
	})

	t.Run("inflight-show-close-and-error-no-stall", func(t *testing.T) {
		var tr previewTracker
		proto := previewProtocol{
			service:      previewServiceDolphin,
			iface:        dolphinPreviewName,
			showMethod:   "ShowFile",
			signature:    "ssbs",
			closeMethod:  "Close",
			visibleProp:  true,
			visibleSig:   true,
			selectionSig: "SelectionEvent",
		}
		// Close arrives while ShowFile is in flight -> immediately followed by Close.
		tr.request(1, "wayland:w1", "", paths, 0)
		step := tr.nextWork()
		snap, ok := tr.prepareShow(step.session, step.revision, proto, ":1.60")
		if !ok {
			t.Fatal("prepareShow returned false")
		}
		done := tr.closeOwner(1)
		if done == nil {
			t.Fatal("closeOwner must wait when ShowFile is in flight")
		}
		tr.finishShow(step.session, proto, ":1.60", step.parent, step.appKey, snap, nil)
		closeStep := tr.nextWork()
		if closeStep.action != previewWorkClose || closeStep.closeProtocol.iface != dolphinPreviewName {
			t.Fatalf("expected immediate Close after in-flight ShowFile, got %+v", closeStep)
		}
		tr.finishCloseIfMatch(closeStep.closeDone)
		select {
		case <-done:
		default:
			t.Fatal("closeDone was not closed after in-flight ShowFile close")
		}

		// ShowFile fails while close is waiting -> closeDone unblocks immediately (no 2s stall).
		tr.request(1, "wayland:w1", "", paths, 0)
		step = tr.nextWork()
		snap, _ = tr.prepareShow(step.session, step.revision, proto, ":1.60")
		done = tr.closeOwner(1)
		tr.finishShow(step.session, proto, ":1.60", step.parent, step.appKey, snap, errors.New("boom"))
		if next := tr.nextWork(); next.action != previewWorkNone {
			t.Fatalf("unexpected work after failed ShowFile: %+v", next)
		}
		select {
		case <-done:
		default:
			t.Fatal("closeDone stalled after failed ShowFile")
		}
	})

	t.Run("kde-kiview-and-dolphin-signals", func(t *testing.T) {
		var tr previewTracker
		ctxProto := previewProtocol{
			service:       previewServiceKiview,
			iface:         kiviewPreviewName,
			showMethod:    "setFileContext",
			signature:     "ssass",
			linkedKeyProp: true,
			selectionSig:  "keyPressesForwarded",
		}
		tr.request(7, "", "nsgo:10:7", paths, 0)
		showComplete(&tr, ctxProto, ":1.70")

		if !tr.onKeyPressesForwarded(kiviewPreviewName, qtKeyRight, 0) || tr.active.index != 1 {
			t.Fatalf("Kiview keyPressesForwarded did not advance index: %+v", tr.active)
		}
		// Another window closing must not affect owner 7.
		if done := tr.closeOwner(8); done != nil || tr.active == nil {
			t.Fatal("unrelated window closed active preview")
		}
		// Foreign app changing linkedAppKey drops ownership.
		otherKey := "dolphin:99"
		tr.onPropertiesChanged(kiviewPreviewName, nil, false, nil, false, &otherKey, false)
		if tr.onKeyPressesForwarded(kiviewPreviewName, qtKeyRight, 0) {
			t.Fatal("Kiview keyPressesForwarded attributed after linkedAppKey takeover")
		}
		// Kiview setFileContext has no close method, so closeOwner returns nil cleanly.
		if done := tr.closeOwner(7); done != nil {
			t.Fatal("closeOwner must not block when protocol has no close method")
		}

		// Kiview showFile + visibilityChanged + closePreview.
		showProto := previewProtocol{
			service:     previewServiceKiview,
			iface:       kiviewPreviewName,
			showMethod:  "showFile",
			signature:   "assb",
			closeMethod: "closePreview",
			visibleProp: true,
			visibleSig:  true,
		}
		tr.request(7, "wayland:tok", "", paths, 0)
		showComplete(&tr, showProto, ":1.71")
		done := tr.closeOwner(7)
		if done == nil {
			t.Fatal("Kiview showFile closeOwner did not queue closePreview")
		}
		step := tr.nextWork()
		if step.action != previewWorkClose || step.closeProtocol.closeMethod != "closePreview" {
			t.Fatalf("Kiview close step = %+v", step)
		}
		tr.finishCloseIfMatch(step.closeDone)
		if wake := tr.onVisibilityChanged(kiviewPreviewName, false); wake {
			t.Fatal("unexpected wake with no pending close")
		}
	})
}
