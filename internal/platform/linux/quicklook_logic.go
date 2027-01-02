//go:build linux && !android

package linux

import (
	"encoding/xml"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	previewName        = "org.gnome.NautilusPreviewer"
	previewPath        = "/org/gnome/NautilusPreviewer"
	previewV2          = "org.gnome.NautilusPreviewer2"
	dolphinPreviewName = "org.kde.DolphinPreviewer"
	dolphinPreviewPath = "/org/kde/DolphinPreviewer"
	kiviewPreviewName  = "org.kde.kiview"
	kiviewPreviewPath  = "/Interface"

	// Qt::Key values forwarded by org.kde.kiview's keyPressesForwarded(ii) signal.
	qtKeyLeft  int32 = 0x01000012
	qtKeyUp    int32 = 0x01000013
	qtKeyRight int32 = 0x01000014
	qtKeyDown  int32 = 0x01000015
)

type previewBackendKind int

const (
	previewBackendNone previewBackendKind = iota
	previewBackendSushi
	previewBackendDolphin
	previewBackendKiview
)

type previewService struct {
	kind previewBackendKind
	name string
	path string
}

var (
	previewServiceSushi   = previewService{kind: previewBackendSushi, name: previewName, path: previewPath}
	previewServiceDolphin = previewService{kind: previewBackendDolphin, name: dolphinPreviewName, path: dolphinPreviewPath}
	previewServiceKiview  = previewService{kind: previewBackendKiview, name: kiviewPreviewName, path: kiviewPreviewPath}
)

// previewProtocol is a previewer service's introspected D-Bus contract.
// Supported real Linux previewer services:
//   - GNOME Sushi (org.gnome.NautilusPreviewer2: ShowFile ssbs/ssb, Close, ParentHandle, Visible, SelectionEvent;
//     legacy org.gnome.NautilusPreviewer: ShowFile sib/sub, Close)
//   - KDE DolphinPreviewer (org.kde.DolphinPreviewer: ShowFile ssbs/ssb, Close, Visible/visibilityChanged, SelectionEvent)
//   - KDE Kiview (org.kde.kiview at /Interface: showFile assb + closePreview + visible/visibilityChanged,
//     or shipping setFileContext ssass + keyPressesForwarded)
type previewProtocol struct {
	service       previewService
	iface         string
	showMethod    string
	signature     string
	closeMethod   string
	parentProp    bool
	visibleProp   bool
	visibleSig    bool
	linkedKeyProp bool
	selectionSig  string
}

func (p previewProtocol) hasVisibility() bool { return p.visibleProp || p.visibleSig }
func (p previewProtocol) canClose() bool      { return p.closeMethod != "" }
func (p previewProtocol) canSelect() bool     { return p.selectionSig != "" }

func isKDEDesktop(currentDesktop string) bool {
	for token := range strings.SplitSeq(currentDesktop, ":") {
		switch strings.ToLower(strings.TrimSpace(token)) {
		case "kde", "plasma":
			return true
		}
	}
	return false
}

// previewServicePreference returns the ordered previewer services to probe for XDG_CURRENT_DESKTOP.
func previewServicePreference(currentDesktop string) []previewService {
	if isKDEDesktop(currentDesktop) {
		return []previewService{previewServiceDolphin, previewServiceKiview, previewServiceSushi}
	}
	return []previewService{previewServiceSushi, previewServiceDolphin, previewServiceKiview}
}

// selectPreviewServices filters running and activatable D-Bus names down to supported previewer services,
// preferring already-running services before activatable ones within the desktop's preference order.
func selectPreviewServices(running, activatable []string, currentDesktop string) []previewService {
	pref := previewServicePreference(currentDesktop)
	runningSet := make(map[string]bool, len(running))
	for _, name := range running {
		runningSet[name] = true
	}
	activatableSet := make(map[string]bool, len(activatable))
	for _, name := range activatable {
		activatableSet[name] = true
	}
	var out []previewService
	seen := make(map[string]bool, len(pref))
	for _, svc := range pref {
		if runningSet[svc.name] {
			out = append(out, svc)
			seen[svc.name] = true
		}
	}
	for _, svc := range pref {
		if !seen[svc.name] && activatableSet[svc.name] {
			out = append(out, svc)
			seen[svc.name] = true
		}
	}
	return out
}

func previewProtocolOf(data string) (previewProtocol, bool) {
	return previewProtocolForService(previewServiceSushi, data)
}

func previewProtocolForService(svc previewService, data string) (previewProtocol, bool) {
	type arg struct {
		Type      string `xml:"type,attr"`
		Direction string `xml:"direction,attr"`
	}
	type method struct {
		Name string `xml:"name,attr"`
		Args []arg  `xml:"arg"`
	}
	type signal struct {
		Name string `xml:"name,attr"`
		Args []arg  `xml:"arg"`
	}
	type property struct {
		Name string `xml:"name,attr"`
		Type string `xml:"type,attr"`
	}
	type ifaceNode struct {
		Name       string     `xml:"name,attr"`
		Methods    []method   `xml:"method"`
		Signals    []signal   `xml:"signal"`
		Properties []property `xml:"property"`
	}
	var node struct {
		Interfaces []ifaceNode `xml:"interface"`
	}
	if xml.Unmarshal([]byte(data), &node) != nil {
		return previewProtocol{}, false
	}

	inSig := func(args []arg) string {
		var sig strings.Builder
		for _, a := range args {
			if a.Direction != "out" {
				sig.WriteString(a.Type)
			}
		}
		return sig.String()
	}
	sigOf := func(args []arg) string {
		var sig strings.Builder
		for _, a := range args {
			sig.WriteString(a.Type)
		}
		return sig.String()
	}
	hasMethod := func(in ifaceNode, name, sig string) bool {
		for _, m := range in.Methods {
			if m.Name == name && inSig(m.Args) == sig {
				return true
			}
		}
		return false
	}
	hasProp := func(in ifaceNode, name, typ string) bool {
		for _, prop := range in.Properties {
			if prop.Name == name && prop.Type == typ {
				return true
			}
		}
		return false
	}
	hasSignal := func(in ifaceNode, name string, sigs ...string) bool {
		for _, s := range in.Signals {
			if s.Name != name {
				continue
			}
			got := sigOf(s.Args)
			if slices.Contains(sigs, got) {
				return true
			}
		}
		return false
	}
	findIface := func(name string) (ifaceNode, bool) {
		for _, in := range node.Interfaces {
			if in.Name == name {
				return in, true
			}
		}
		return ifaceNode{}, false
	}

	switch svc.kind {
	case previewBackendSushi:
		if in, ok := findIface(previewV2); ok {
			for _, m := range in.Methods {
				if m.Name != "ShowFile" {
					continue
				}
				sig := inSig(m.Args)
				if sig != "ssbs" && sig != "ssb" {
					continue
				}
				p := previewProtocol{
					service:     svc,
					iface:       previewV2,
					showMethod:  "ShowFile",
					signature:   sig,
					parentProp:  hasProp(in, "ParentHandle", "s"),
					visibleProp: hasProp(in, "Visible", "b"),
				}
				if hasMethod(in, "Close", "") {
					p.closeMethod = "Close"
				}
				if hasSignal(in, "SelectionEvent", "q", "u") {
					p.selectionSig = "SelectionEvent"
				}
				return p, true
			}
		}
		if in, ok := findIface(previewName); ok {
			for _, m := range in.Methods {
				if m.Name != "ShowFile" {
					continue
				}
				sig := inSig(m.Args)
				if sig != "sib" && sig != "sub" {
					continue
				}
				p := previewProtocol{
					service:    svc,
					iface:      previewName,
					showMethod: "ShowFile",
					signature:  sig,
				}
				if hasMethod(in, "Close", "") {
					p.closeMethod = "Close"
				}
				return p, true
			}
		}

	case previewBackendDolphin:
		if in, ok := findIface(dolphinPreviewName); ok {
			for _, m := range in.Methods {
				if m.Name != "ShowFile" {
					continue
				}
				sig := inSig(m.Args)
				if sig != "ssbs" && sig != "ssb" {
					continue
				}
				p := previewProtocol{
					service:     svc,
					iface:       dolphinPreviewName,
					showMethod:  "ShowFile",
					signature:   sig,
					parentProp:  hasProp(in, "ParentHandle", "s"),
					visibleProp: hasProp(in, "Visible", "b"),
					visibleSig:  hasSignal(in, "visibilityChanged", "b"),
				}
				if hasMethod(in, "Close", "") {
					p.closeMethod = "Close"
				}
				if hasSignal(in, "SelectionEvent", "u", "q") {
					p.selectionSig = "SelectionEvent"
				}
				return p, true
			}
		}

	case previewBackendKiview:
		if in, ok := findIface(kiviewPreviewName); ok {
			// Prefer Kiview's Sushi-style showFile(assb) API when present.
			if hasMethod(in, "showFile", "assb") {
				p := previewProtocol{
					service:     svc,
					iface:       kiviewPreviewName,
					showMethod:  "showFile",
					signature:   "assb",
					visibleProp: hasProp(in, "visible", "b") || hasProp(in, "Visible", "b"),
					visibleSig:  hasSignal(in, "visibilityChanged", "b"),
				}
				if hasMethod(in, "closePreview", "") {
					p.closeMethod = "closePreview"
				}
				return p, true
			}
			// Fall back to Kiview's shipping setFileContext(ssass) API.
			if hasMethod(in, "setFileContext", "ssass") {
				p := previewProtocol{
					service:       svc,
					iface:         kiviewPreviewName,
					showMethod:    "setFileContext",
					signature:     "ssass",
					linkedKeyProp: hasProp(in, "linkedAppKey", "s"),
				}
				if hasMethod(in, "closePreview", "") {
					p.closeMethod = "closePreview"
				}
				if hasSignal(in, "keyPressesForwarded", "ii") {
					p.selectionSig = "keyPressesForwarded"
				}
				return p, true
			}
		}
	}
	return previewProtocol{}, false
}

func previewFileURI(path string) string { return (&url.URL{Scheme: "file", Path: path}).String() }

// parseX11ParentXID extracts an X11 window ID from an XDG portal parent handle ("x11:<hex>").
func parseX11ParentXID(parent string) uint32 {
	hexID, ok := strings.CutPrefix(parent, "x11:")
	if !ok || hexID == "" {
		return 0
	}
	xid, err := strconv.ParseUint(hexID, 16, 32)
	if err != nil {
		return 0
	}
	return uint32(xid)
}

// formatKWindowSystemParent converts an XDG portal parent handle into the format accepted by
// KF6 KWindowSystem::setMainWindow(QWindow*, const QString&): bare xdg-foreign handle on Wayland,
// or "0x<hex>" on X11.
func formatKWindowSystemParent(parent string) string {
	if handle, ok := strings.CutPrefix(parent, "wayland:"); ok {
		return handle
	}
	if hexID, ok := strings.CutPrefix(parent, "x11:"); ok && hexID != "" {
		if _, err := strconv.ParseUint(hexID, 16, 64); err == nil {
			return "0x" + hexID
		}
	}
	return ""
}

// previewSelection maps GTK's directional events to the requested files, stopping at the ends. A tab move is not a file-selection event.
func previewSelection(index, count int, direction uint32) (int, bool) {
	if count <= 0 {
		return 0, false
	}
	next := index
	switch direction {
	case 2, 4: // GTK_DIR_UP, GTK_DIR_LEFT
		next--
	case 3, 5: // GTK_DIR_DOWN, GTK_DIR_RIGHT
		next++
	default:
		return index, false
	}
	next = min(max(next, 0), count-1)
	return next, next != index
}

// previewQtKeySelection maps unmodified Qt arrow keys from Kiview's keyPressesForwarded signal to file indices.
func previewQtKeySelection(index, count int, key, modifiers int32) (int, bool) {
	if count <= 0 || modifiers != 0 {
		return min(max(index, 0), max(count-1, 0)), false
	}
	next := index
	switch key {
	case qtKeyLeft, qtKeyUp:
		next--
	case qtKeyRight, qtKeyDown:
		next++
	default:
		return index, false
	}
	next = min(max(next, 0), count-1)
	return next, next != index
}

// previewShowCall describes a formatted D-Bus call to display or update a file preview.
type previewShowCall struct {
	service      previewService
	iface        string
	method       string
	signature    string
	uri          string
	files        []string
	parent       string
	xid          uint32
	appKey       string
	rootDir      string
	selectedFile string
	toggle       bool
	token        string
}

func buildPreviewShowCall(proto previewProtocol, paths []string, index int, parent, appKey string) (previewShowCall, bool) {
	if len(paths) == 0 || proto.iface == "" || proto.showMethod == "" {
		return previewShowCall{}, false
	}
	index = min(max(index, 0), len(paths)-1)
	selected := paths[index]
	call := previewShowCall{
		service:   proto.service,
		iface:     proto.iface,
		method:    proto.showMethod,
		signature: proto.signature,
	}
	switch proto.signature {
	case "ssbs", "ssb":
		call.uri = previewFileURI(selected)
		call.parent = parent
		call.toggle = false
		call.token = ""
		return call, true
	case "sib", "sub":
		call.uri = previewFileURI(selected)
		call.xid = parseX11ParentXID(parent)
		call.toggle = false
		return call, true
	case "assb":
		// Kiview's showFile always opens the first entry in files. Pass the full list when starting at
		// index 0 so Kiview's own navigation controls can browse it, or just the selected file otherwise.
		if index == 0 {
			call.files = make([]string, len(paths))
			for i, p := range paths {
				call.files[i] = previewFileURI(p)
			}
		} else {
			call.files = []string{previewFileURI(selected)}
		}
		call.parent = formatKWindowSystemParent(parent)
		call.toggle = false
		return call, true
	case "ssass":
		if appKey == "" {
			appKey = "nsgo"
		}
		call.appKey = appKey
		call.rootDir = filepath.Dir(selected)
		call.files = slices.Clone(paths)
		call.selectedFile = selected
		return call, true
	default:
		return previewShowCall{}, false
	}
}

func previewPropertyInterface(serviceName string) string {
	switch serviceName {
	case previewName:
		return previewV2
	case dolphinPreviewName:
		return dolphinPreviewName
	case kiviewPreviewName:
		return kiviewPreviewName
	default:
		return ""
	}
}

// previewSession tracks a window's active QuickLook request and its ownership of the external previewer.
type previewSession struct {
	ownerID      uintptr
	parent       string
	appKey       string
	paths        []string
	index        int
	protocol     previewProtocol
	serviceOwner string
	shown        bool
}

type previewCloseRequest struct {
	service      previewService
	protocol     previewProtocol
	parent       string
	serviceOwner string
	appKey       string
	done         chan struct{}
}

type previewWorkAction int

const (
	previewWorkNone previewWorkAction = iota
	previewWorkShow
	previewWorkClose
)

type previewWorkStep struct {
	action         previewWorkAction
	session        *previewSession
	revision       uint64
	paths          []string
	index          int
	parent         string
	appKey         string
	cachedService  previewService
	cachedOwner    string
	cachedProtocol previewProtocol
	cachedValid    bool
	closeProtocol  previewProtocol
	closeDone      chan struct{}
}

type previewShowSnapshot struct {
	visibility     uint64
	parentRevision uint64
	ownerRevision  uint64
	linkedKeyRev   uint64
}

// previewTracker holds the pure-Go state machine shared by the GTK main loop, D-Bus signal handlers,
// and the coalesced D-Bus worker goroutine. Callers synchronize access externally.
type previewTracker struct {
	active    *previewSession
	closing   *previewCloseRequest
	inFlight  bool
	revision  uint64
	attempted uint64

	serviceName    string
	serviceOwner   string
	ownerRevision  uint64
	parent         string
	parentKnown    bool
	parentRevision uint64
	visible        bool
	visibleKnown   bool
	visibility     uint64
	linkedAppKey   string
	linkedKeyKnown bool
	linkedKeyRev   uint64

	cachedService  previewService
	cachedOwner    string
	cachedProtocol previewProtocol
	cachedValid    bool
}

func (t *previewTracker) request(ownerID uintptr, parent, appKey string, paths []string, index int) {
	if len(paths) == 0 {
		return
	}
	index = min(max(index, 0), len(paths)-1)
	p := &previewSession{
		ownerID: ownerID,
		parent:  parent,
		appKey:  appKey,
		paths:   slices.Clone(paths),
		index:   index,
	}
	if prev := t.active; prev != nil && prev.ownerID == ownerID && prev.shown && prev.parent == parent {
		p.protocol = prev.protocol
		p.serviceOwner = prev.serviceOwner
		p.shown = true
	}
	t.active = p
	t.finishClose()
	t.revision++
}

func (t *previewTracker) finishClose() {
	if t.closing != nil {
		if t.closing.done != nil {
			close(t.closing.done)
		}
		t.closing = nil
	}
}

func (t *previewTracker) closeOwner(ownerID uintptr) chan struct{} {
	p := t.active
	if p == nil || p.ownerID != ownerID {
		return nil
	}
	t.finishClose()
	t.active = nil
	t.revision++

	switch {
	case p.shown && p.protocol.canClose() && t.sessionOwned(p):
		done := make(chan struct{})
		t.closing = &previewCloseRequest{
			service:      p.protocol.service,
			protocol:     p.protocol,
			parent:       p.parent,
			serviceOwner: p.serviceOwner,
			appKey:       p.appKey,
			done:         done,
		}
		return done
	case t.inFlight:
		done := make(chan struct{})
		t.closing = &previewCloseRequest{
			parent: p.parent,
			appKey: p.appKey,
			done:   done,
		}
		return done
	default:
		return nil
	}
}

func (t *previewTracker) sessionOwned(p *previewSession) bool {
	if p == nil || !p.shown {
		return false
	}
	return t.ownsPanel(p.protocol, p.parent, p.serviceOwner, p.appKey)
}

func (t *previewTracker) closeOwned(c *previewCloseRequest) bool {
	if c == nil || !c.protocol.canClose() {
		return false
	}
	return t.ownsPanel(c.protocol, c.parent, c.serviceOwner, c.appKey)
}

func (t *previewTracker) ownsPanel(proto previewProtocol, parent, serviceOwner, appKey string) bool {
	if proto.service.name == "" || t.serviceName != proto.service.name {
		return false
	}
	if serviceOwner != "" && t.serviceOwner != serviceOwner {
		return false
	}
	if serviceOwner == "" && t.serviceOwner == "" && !proto.hasVisibility() && !proto.parentProp {
		// Never reactivate a stopped legacy v1 service without a live bus owner.
		return false
	}
	if proto.hasVisibility() && !t.visible {
		return false
	}
	if proto.parentProp {
		if !t.parentKnown || t.parent != parent {
			return false
		}
	}
	if proto.linkedKeyProp && t.linkedKeyKnown && appKey != "" && t.linkedAppKey != appKey {
		return false
	}
	return true
}

func (t *previewTracker) nextWork() previewWorkStep {
	if t.active == nil {
		if t.closing != nil {
			if t.closeOwned(t.closing) {
				return previewWorkStep{
					action:        previewWorkClose,
					closeProtocol: t.closing.protocol,
					closeDone:     t.closing.done,
				}
			}
			t.finishClose()
		}
		return previewWorkStep{action: previewWorkNone}
	}
	if t.revision == t.attempted {
		return previewWorkStep{action: previewWorkNone}
	}
	p := t.active
	t.attempted = t.revision
	t.inFlight = true
	return previewWorkStep{
		action:         previewWorkShow,
		session:        p,
		revision:       t.revision,
		paths:          slices.Clone(p.paths),
		index:          p.index,
		parent:         p.parent,
		appKey:         p.appKey,
		cachedService:  t.cachedService,
		cachedOwner:    t.cachedOwner,
		cachedProtocol: t.cachedProtocol,
		cachedValid:    t.cachedValid,
	}
}

func (t *previewTracker) abortShow() {
	t.inFlight = false
}

func (t *previewTracker) prepareShow(p *previewSession, revision uint64, proto previewProtocol, serviceOwner string) (previewShowSnapshot, bool) {
	if t.active != p || t.revision != revision {
		t.inFlight = false
		return previewShowSnapshot{}, false
	}
	switchingService := t.serviceName != proto.service.name
	switchingOwner := !switchingService && t.serviceOwner != "" && serviceOwner != "" && t.serviceOwner != serviceOwner
	if switchingService || switchingOwner {
		t.serviceName = proto.service.name
		t.serviceOwner = serviceOwner
		t.ownerRevision++
		t.parent, t.parentKnown = "", false
		t.parentRevision++
		t.visible, t.visibleKnown = false, false
		t.visibility++
		t.linkedAppKey, t.linkedKeyKnown = "", false
		t.linkedKeyRev++
	} else {
		t.serviceName = proto.service.name
		if serviceOwner != "" {
			t.serviceOwner = serviceOwner
		}
	}
	if serviceOwner != "" {
		t.cachedService = proto.service
		t.cachedOwner = serviceOwner
		t.cachedProtocol = proto
		t.cachedValid = true
	}
	p.protocol = proto
	p.serviceOwner = t.serviceOwner
	return previewShowSnapshot{
		visibility:     t.visibility,
		parentRevision: t.parentRevision,
		ownerRevision:  t.ownerRevision,
		linkedKeyRev:   t.linkedKeyRev,
	}, true
}

func (t *previewTracker) finishShow(p *previewSession, proto previewProtocol, serviceOwner, parent, appKey string, snap previewShowSnapshot, err error) {
	t.inFlight = false
	if err != nil {
		return
	}
	if t.serviceName != proto.service.name || t.ownerRevision != snap.ownerRevision {
		return
	}
	// ShowFile may reuse a window that was already visible when this client subscribed.
	// Respect any explicit visibility signal that arrived while the call was in flight.
	if t.visibility == snap.visibility {
		t.visible = true
		t.visibleKnown = true
	}
	if proto.parentProp && t.parentRevision == snap.parentRevision {
		t.parent = parent
		t.parentKnown = true
	}
	if proto.linkedKeyProp && t.linkedKeyRev == snap.linkedKeyRev {
		t.linkedAppKey = appKey
		t.linkedKeyKnown = true
	}
	stillVisible := !proto.hasVisibility() || t.visible
	ownerMatch := !proto.parentProp || (t.parentKnown && t.parent == parent)
	shown := stillVisible && ownerMatch
	if t.active == p {
		p.shown = shown
	}
	if t.active == nil && t.closing != nil && t.closing.protocol.service.name == "" && shown && proto.canClose() {
		t.closing.service = proto.service
		t.closing.protocol = proto
		t.closing.serviceOwner = serviceOwner
	}
}

func (t *previewTracker) finishCloseIfMatch(done chan struct{}) {
	if t.closing != nil && t.closing.done == done {
		t.finishClose()
	}
}

func (t *previewTracker) onSelectionEvent(iface string, direction uint32) bool {
	p := t.active
	if p == nil || p.protocol.selectionSig != "SelectionEvent" || p.protocol.iface != iface || !t.sessionOwned(p) {
		return false
	}
	next, changed := previewSelection(p.index, len(p.paths), direction)
	if !changed {
		return false
	}
	p.index = next
	t.revision++
	return true
}

func (t *previewTracker) onKeyPressesForwarded(iface string, key, modifiers int32) bool {
	p := t.active
	if p == nil || p.protocol.selectionSig != "keyPressesForwarded" || p.protocol.iface != iface || !t.sessionOwned(p) {
		return false
	}
	next, changed := previewQtKeySelection(p.index, len(p.paths), key, modifiers)
	if !changed {
		return false
	}
	p.index = next
	t.revision++
	return true
}

func (t *previewTracker) onPropertiesChanged(
	iface string,
	changedParent *string, parentInvalidated bool,
	changedVisible *bool, visibleInvalidated bool,
	changedAppKey *string, appKeyInvalidated bool,
) bool {
	if t.serviceName == "" || iface != previewPropertyInterface(t.serviceName) {
		return false
	}
	if changedParent != nil {
		t.parent = *changedParent
		t.parentKnown = true
		t.parentRevision++
		if t.active != nil && t.active.protocol.parentProp && *changedParent != t.active.parent {
			t.active.shown = false
		}
	}
	if parentInvalidated {
		t.parentKnown = false
		t.parentRevision++
		if t.active != nil && t.active.protocol.parentProp {
			t.active.shown = false
		}
	}
	if changedVisible != nil {
		t.visible = *changedVisible
		t.visibleKnown = true
		t.visibility++
		if !*changedVisible && t.active != nil {
			t.active.shown = false
		}
	}
	if visibleInvalidated {
		t.visible = false
		t.visibleKnown = false
		t.visibility++
		if t.active != nil {
			t.active.shown = false
		}
	}
	if changedAppKey != nil {
		t.linkedAppKey = *changedAppKey
		t.linkedKeyKnown = true
		t.linkedKeyRev++
		if t.active != nil && t.active.appKey != "" && *changedAppKey != t.active.appKey {
			t.active.shown = false
		}
	}
	if appKeyInvalidated {
		t.linkedKeyKnown = false
		t.linkedKeyRev++
	}
	return t.closing != nil
}

func (t *previewTracker) onVisibilityChanged(iface string, visible bool) bool {
	return t.onPropertiesChanged(iface, nil, false, &visible, false, nil, false)
}

// onNameOwnerChanged tracks D-Bus service startup, exit, and replacement.
// A cold-start notification for the service instance we just activated preserves its state;
// service exit or replacement clears attribution so keys and Close never affect a new process.
func (t *previewTracker) onNameOwnerChanged(busName, oldOwner, newOwner string) {
	if t.cachedValid && busName == t.cachedService.name && (newOwner == "" || newOwner != t.cachedOwner) {
		t.cachedValid = false
		t.cachedOwner = ""
	}
	if busName != t.serviceName {
		return
	}
	if oldOwner == "" && newOwner != "" && (t.serviceOwner == "" || t.serviceOwner == newOwner) {
		t.serviceOwner = newOwner
		return
	}
	t.serviceOwner = newOwner
	t.ownerRevision++
	t.parent, t.parentKnown = "", false
	t.parentRevision++
	t.visible, t.visibleKnown = false, false
	t.visibility++
	t.linkedAppKey, t.linkedKeyKnown = "", false
	t.linkedKeyRev++
	if t.active != nil {
		t.active.shown = false
	}
	t.finishClose()
}
