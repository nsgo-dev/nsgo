//go:build linux && !android

package linux

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

const (
	ibusFactoryPath      = "/org/freedesktop/IBus/Factory"
	ibusFactoryInterface = "org.freedesktop.IBus.Factory"
	ibusEngineInterface  = "org.freedesktop.IBus.Engine"
	ibusEnginePathPrefix = "/org/freedesktop/IBus/Engine/"
)

const ibusIntrospection = `
<node>
  <interface name="org.freedesktop.IBus.Factory">
    <method name="CreateEngine">
      <arg name="engine_name" type="s" direction="in"/>
      <arg name="path" type="o" direction="out"/>
    </method>
    <method name="Destroy"/>
  </interface>
  <interface name="org.freedesktop.IBus.Engine">
    <method name="ProcessKeyEvent">
      <arg name="keyval" type="u" direction="in"/>
      <arg name="keycode" type="u" direction="in"/>
      <arg name="state" type="u" direction="in"/>
      <arg name="handled" type="b" direction="out"/>
    </method>
    <method name="SetCursorLocation">
      <arg name="x" type="i" direction="in"/>
      <arg name="y" type="i" direction="in"/>
      <arg name="w" type="i" direction="in"/>
      <arg name="h" type="i" direction="in"/>
    </method>
    <method name="SetCursorLocationRelative">
      <arg name="x" type="i" direction="in"/>
      <arg name="y" type="i" direction="in"/>
      <arg name="w" type="i" direction="in"/>
      <arg name="h" type="i" direction="in"/>
    </method>
    <method name="FocusIn"/>
    <method name="FocusInId">
      <arg name="object_path" type="s" direction="in"/>
      <arg name="client" type="s" direction="in"/>
    </method>
    <method name="FocusOut"/>
    <method name="FocusOutId">
      <arg name="object_path" type="s" direction="in"/>
    </method>
    <method name="Reset"/>
    <method name="Enable"/>
    <method name="Disable"/>
    <method name="PageUp"/>
    <method name="PageDown"/>
    <method name="CursorUp"/>
    <method name="CursorDown"/>
    <method name="CandidateClicked">
      <arg name="index" type="u" direction="in"/>
      <arg name="button" type="u" direction="in"/>
      <arg name="state" type="u" direction="in"/>
    </method>
    <method name="PropertyActivate">
      <arg name="prop_name" type="s" direction="in"/>
      <arg name="prop_state" type="u" direction="in"/>
    </method>
    <method name="SetCapabilities">
      <arg name="caps" type="u" direction="in"/>
    </method>
    <method name="SetSurroundingText">
      <arg name="text" type="v" direction="in"/>
      <arg name="cursor_pos" type="u" direction="in"/>
      <arg name="anchor_pos" type="u" direction="in"/>
    </method>
    <method name="SetContentType">
      <arg name="purpose" type="u" direction="in"/>
      <arg name="hints" type="u" direction="in"/>
    </method>
    <method name="Destroy"/>
    <signal name="CommitText"><arg name="text" type="v"/></signal>
    <signal name="UpdatePreeditText">
      <arg name="text" type="v"/>
      <arg name="cursor_pos" type="u"/>
      <arg name="visible" type="b"/>
    </signal>
    <signal name="HidePreeditText"/>
    <signal name="DeleteSurroundingText">
      <arg name="offset" type="i"/>
      <arg name="nchars" type="u"/>
    </signal>
    <signal name="ForwardKeyEvent">
      <arg name="keyval" type="u"/>
      <arg name="keycode" type="u"/>
      <arg name="state" type="u"/>
    </signal>
  </interface>
</node>`

type keyboardSessionFactory func(driver.KeyboardProxy) (engine.App, engine.HostOptions, driver.KeyboardSessionHandler)

type linuxKeyboardServer struct {
	bus          uintptr
	factory      keyboardSessionFactory
	opts         driver.KeyboardRuntimeOptions
	nodeInfo     uintptr
	factoryRegID uint32
	ownerID      uint32
	nextEngine   atomic.Uint64
	quit         atomic.Bool

	mu      sync.Mutex
	engines map[string]*linuxKeyboardEngine
	tasks   []func()
}

type linuxKeyboardEngine struct {
	server  *linuxKeyboardServer
	path    string
	regID   uint32
	proxy   *linuxKeyboardProxy
	handler driver.KeyboardSessionHandler
	panel   *linuxKeyboardPanel
	active  bool
}

type linuxKeyboardPanel struct {
	win     uintptr
	view    *View
	size    driver.Size
	visible bool
}

var (
	linuxKeyboardMu     sync.Mutex
	linuxKeyboardActive *linuxKeyboardServer
	linuxKeyboardCBOnce sync.Once
	cbIBusMethod        uintptr
	cbIBusIdle          uintptr
	ibusVTable          gDBusInterfaceVTable
)

func ensureIBusCallbacks() {
	linuxKeyboardCBOnce.Do(func() {
		cbIBusMethod = ffi.IbusMethodCall(ibusMethodCall)
		cbIBusIdle = ffi.IbusIdleCallback(ibusIdleCallback)
		ibusVTable = gDBusInterfaceVTable{MethodCall: cbIBusMethod}
	})
}

// RunKeyboard connects to the IBus daemon over D-Bus, registers an
// org.freedesktop.IBus.Factory object, serves engine instances with optional
// GTK 4 floating candidate panels, and runs the GLib main loop until Destroy.
func RunKeyboard(makeSession keyboardSessionFactory, opts driver.KeyboardRuntimeOptions) error {
	if makeSession == nil {
		return errors.New("nsgo: nil keyboard factory")
	}
	if err := openLibs(); err != nil {
		return fmt.Errorf("nsgo: Linux keyboard needs GTK 4 and GIO: %w", err)
	}
	runtime.LockOSThread()
	trayBind()
	ensureIBusCallbacks()

	bus := ibusBus()
	if bus == 0 {
		return errors.New("nsgo: could not connect to IBus daemon (is IBus running?)")
	}
	var gerr uintptr
	nodeInfo := ffi.GDbusNodeInfoNewForXml(cstr(ibusIntrospection), &gerr)
	if gerr != 0 {
		msg := goString((*gError)(cPointer(gerr)).message)
		ffi.GErrorFree(gerr)
		return fmt.Errorf("nsgo: IBus introspection: %s", msg)
	}
	factoryInfo := ffi.GDbusNodeInfoLookupInterface(nodeInfo, cstr(ibusFactoryInterface))
	if factoryInfo == 0 {
		return errors.New("nsgo: missing IBus factory interface info")
	}

	srv := &linuxKeyboardServer{
		bus:      bus,
		factory:  makeSession,
		opts:     opts,
		nodeInfo: nodeInfo,
		engines:  map[string]*linuxKeyboardEngine{},
	}
	linuxKeyboardMu.Lock()
	linuxKeyboardActive = srv
	linuxKeyboardMu.Unlock()
	defer func() {
		srv.closeAll()
		linuxKeyboardMu.Lock()
		if linuxKeyboardActive == srv {
			linuxKeyboardActive = nil
		}
		linuxKeyboardMu.Unlock()
	}()

	srv.factoryRegID = gDBusConnectionRegisterObject(bus, cstr(ibusFactoryPath), factoryInfo, &ibusVTable, 0, 0, &gerr)
	if gerr != 0 {
		msg := goString((*gError)(cPointer(gerr)).message)
		ffi.GErrorFree(gerr)
		return fmt.Errorf("nsgo: register IBus factory: %s", msg)
	}
	srv.ownerID = ffi.GBusOwnNameOnConnection(bus, cstr(ibusBusName(opts.ID)), 0, 0, 0, 0, 0)

	for !srv.quit.Load() {
		ffi.GMainContextIteration(0, 1)
	}
	return nil
}

func (s *linuxKeyboardServer) postMain(fn func()) {
	s.mu.Lock()
	wake := len(s.tasks) == 0
	s.tasks = append(s.tasks, fn)
	s.mu.Unlock()
	if wake {
		gIdleAdd(cbIBusIdle, 0)
	}
}

func ibusIdleCallback(uintptr) int32 {
	linuxKeyboardMu.Lock()
	srv := linuxKeyboardActive
	linuxKeyboardMu.Unlock()
	if srv == nil {
		return 0
	}
	srv.mu.Lock()
	tasks := srv.tasks
	srv.tasks = nil
	srv.mu.Unlock()
	for _, fn := range tasks {
		fn()
	}
	return 0
}

func (s *linuxKeyboardServer) closeAll() {
	s.mu.Lock()
	engines := make([]*linuxKeyboardEngine, 0, len(s.engines))
	for _, e := range s.engines {
		engines = append(engines, e)
	}
	s.engines = map[string]*linuxKeyboardEngine{}
	s.mu.Unlock()
	for _, e := range engines {
		e.destroy()
	}
	if s.ownerID != 0 {
		ffi.GBusUnownName(s.ownerID)
		s.ownerID = 0
	}
	if s.factoryRegID != 0 {
		ffi.GDbusConnectionUnregisterObject(s.bus, s.factoryRegID)
		s.factoryRegID = 0
	}
}

func ibusMethodCall(_, _, pathPtr, ifacePtr, methodPtr, params, invocation, _ uintptr) {
	linuxKeyboardMu.Lock()
	srv := linuxKeyboardActive
	linuxKeyboardMu.Unlock()
	if srv == nil {
		ffi.GDbusMethodInvocationReturnDbusError(invocation, cstr("org.freedesktop.DBus.Error.Failed"), cstr("keyboard server stopped"))
		return
	}
	objPath := goString(pathPtr)
	iface := goString(ifacePtr)
	method := goString(methodPtr)

	if iface == ibusFactoryInterface {
		srv.handleFactoryMethod(method, invocation)
		return
	}
	if iface == ibusEngineInterface {
		srv.handleEngineMethod(objPath, method, params, invocation)
		return
	}
	ffi.GDbusMethodInvocationReturnDbusError(invocation, cstr("org.freedesktop.DBus.Error.UnknownInterface"), cstr(iface))
}

func (s *linuxKeyboardServer) handleFactoryMethod(method string, invocation uintptr) {
	switch method {
	case "CreateEngine":
		eng, err := s.createEngine()
		if err != nil {
			ffi.GDbusMethodInvocationReturnDbusError(invocation, cstr("org.freedesktop.DBus.Error.Failed"), cstr(err.Error()))
			return
		}
		v := ffi.GVariantNewObjectPath(cstr(eng.path))
		ffi.GDbusMethodInvocationReturnValue(invocation, ffi.GVariantNewTuple(&v, 1))
	case "Destroy":
		ffi.GDbusMethodInvocationReturnValue(invocation, 0)
		s.quit.Store(true)
		ffi.GMainContextWakeup(0)
	default:
		ffi.GDbusMethodInvocationReturnDbusError(invocation, cstr("org.freedesktop.DBus.Error.UnknownMethod"), cstr(method))
	}
}

func (s *linuxKeyboardServer) createEngine() (*linuxKeyboardEngine, error) {
	id := s.nextEngine.Add(1)
	objPath := fmt.Sprintf("%s%d", ibusEnginePathPrefix, id)
	engInfo := ffi.GDbusNodeInfoLookupInterface(s.nodeInfo, cstr(ibusEngineInterface))
	if engInfo == 0 {
		return nil, errors.New("missing IBus engine interface info")
	}

	eng := &linuxKeyboardEngine{
		server: s,
		path:   objPath,
	}
	proxy := &linuxKeyboardProxy{
		eng:       eng,
		panelSize: s.opts.DefaultPanelSize,
		traits:    driver.KeyboardTraits{HasFullAccess: true},
	}
	eng.proxy = proxy

	app, hostOpts, handler := s.factory(proxy)
	eng.handler = handler
	if app != nil {
		if panel, err := newLinuxKeyboardPanel(app, hostOpts, s.opts); err == nil {
			eng.panel = panel
		}
	}

	var gerr uintptr
	regID := gDBusConnectionRegisterObject(s.bus, cstr(objPath), engInfo, &ibusVTable, 0, 0, &gerr)
	if gerr != 0 {
		msg := goString((*gError)(cPointer(gerr)).message)
		ffi.GErrorFree(gerr)
		eng.destroy()
		return nil, errors.New(msg)
	}
	eng.regID = regID

	s.mu.Lock()
	s.engines[objPath] = eng
	s.mu.Unlock()
	return eng, nil
}

func (s *linuxKeyboardServer) handleEngineMethod(objPath, method string, params, invocation uintptr) {
	s.mu.Lock()
	eng := s.engines[objPath]
	s.mu.Unlock()
	if eng == nil {
		ffi.GDbusMethodInvocationReturnDbusError(invocation, cstr("org.freedesktop.DBus.Error.UnknownObject"), cstr(objPath))
		return
	}

	switch method {
	case "ProcessKeyEvent":
		keyval := variantUint32(params, 0)
		keycode := variantUint32(params, 1)
		state := variantUint32(params, 2)
		handled := false
		if eng.handler.OnKey != nil {
			handled = eng.handler.OnKey(ibusKeyEvent(keyval, keycode, state))
		}
		v := ffi.GVariantNewBoolean(boolInt(handled))
		ffi.GDbusMethodInvocationReturnValue(invocation, ffi.GVariantNewTuple(&v, 1))
	case "FocusIn", "FocusInId", "Enable":
		if !eng.active {
			eng.active = true
			if eng.handler.OnActivate != nil {
				eng.handler.OnActivate()
			}
		}
		ffi.GDbusMethodInvocationReturnValue(invocation, 0)
	case "FocusOut", "FocusOutId", "Disable":
		if eng.panel != nil {
			eng.panel.hide()
		}
		if eng.active {
			eng.active = false
			if eng.handler.OnDeactivate != nil {
				eng.handler.OnDeactivate()
			}
		}
		ffi.GDbusMethodInvocationReturnValue(invocation, 0)
	case "Reset":
		if eng.handler.OnReset != nil {
			eng.handler.OnReset()
		}
		ffi.GDbusMethodInvocationReturnValue(invocation, 0)
	case "SetCursorLocation", "SetCursorLocationRelative":
		x := variantInt32(params, 0)
		y := variantInt32(params, 1)
		w := variantInt32(params, 2)
		h := variantInt32(params, 3)
		rect := driver.Bounds{
			Origin: driver.Point{X: driver.Points(x), Y: driver.Points(y)},
			Size:   driver.Size{Width: driver.Points(w), Height: driver.Points(h)},
		}
		eng.proxy.setCursorRect(rect)
		if eng.handler.OnCursorRectChange != nil {
			eng.handler.OnCursorRectChange(rect)
		}
		ffi.GDbusMethodInvocationReturnValue(invocation, 0)
	case "SetSurroundingText":
		text := ibusTextFromVariant(params, 0)
		cursorPos := variantUint32(params, 1)
		anchorPos := variantUint32(params, 2)
		eng.proxy.setContext(splitIBusSurrounding(text, cursorPos, anchorPos))
		if eng.handler.OnContextChange != nil {
			eng.handler.OnContextChange()
		}
		ffi.GDbusMethodInvocationReturnValue(invocation, 0)
	case "SetContentType":
		purpose := variantUint32(params, 0)
		hints := variantUint32(params, 1)
		eng.proxy.setTraits(ibusPurposeToTraits(purpose, hints))
		if eng.handler.OnContextChange != nil {
			eng.handler.OnContextChange()
		}
		ffi.GDbusMethodInvocationReturnValue(invocation, 0)
	case "Destroy":
		s.mu.Lock()
		delete(s.engines, objPath)
		s.mu.Unlock()
		eng.destroy()
		ffi.GDbusMethodInvocationReturnValue(invocation, 0)
	default:
		// Acknowledge optional IBus methods (SetCapabilities, PageUp, PropertyActivate, etc.).
		ffi.GDbusMethodInvocationReturnValue(invocation, 0)
	}
}

func (e *linuxKeyboardEngine) destroy() {
	if e.panel != nil {
		e.panel.close()
		e.panel = nil
	}
	if e.active {
		e.active = false
		if e.handler.OnDeactivate != nil {
			e.handler.OnDeactivate()
		}
	}
	if e.regID != 0 {
		ffi.GDbusConnectionUnregisterObject(e.server.bus, e.regID)
		e.regID = 0
	}
}

func variantUint32(tuple uintptr, i int) uint32 {
	child := ffi.GVariantGetChildValue(tuple, uintptr(i))
	defer ffi.GVariantUnref(child)
	return ffi.GVariantGetUint32(child)
}

// ibusTextVariant encodes text as an IBusText GVariant: (sa{sv}sv) wrapped in a variant.
func ibusTextVariant(text string) uintptr {
	emptyDict := menuDict(nil)
	emptyAttrs := menuArray("v", nil)
	attrListElems := []uintptr{
		ffi.GVariantNewString(cstr("IBusAttrList")),
		menuDict(nil),
		emptyAttrs,
	}
	attrList := ffi.GVariantNewVariant(ffi.GVariantNewTuple(&attrListElems[0], uintptr(len(attrListElems))))
	elems := []uintptr{
		ffi.GVariantNewString(cstr("IBusText")),
		emptyDict,
		ffi.GVariantNewString(cstr(text)),
		attrList,
	}
	return ffi.GVariantNewVariant(ffi.GVariantNewTuple(&elems[0], uintptr(len(elems))))
}

// ibusTextFromVariant extracts the text string (index 2) from an IBusText GVariant argument.
func ibusTextFromVariant(tuple uintptr, i int) string {
	child := ffi.GVariantGetChildValue(tuple, uintptr(i))
	defer ffi.GVariantUnref(child)
	cur := child
	owned := false
	for goString(ffi.GVariantGetTypeString(cur)) == "v" {
		next := ffi.GVariantGetVariant(cur)
		if owned {
			ffi.GVariantUnref(cur)
		}
		cur = next
		owned = true
	}
	if owned {
		defer ffi.GVariantUnref(cur)
	}
	if ffi.GVariantNChildren(cur) < 3 {
		return ""
	}
	return variantString(cur, 2)
}

func newLinuxKeyboardPanel(app engine.App, hostOpts engine.HostOptions, opts driver.KeyboardRuntimeOptions) (*linuxKeyboardPanel, error) {
	v, err := NewView(app, Options{
		Title:      opts.Name,
		Name:       opts.Name,
		ID:         opts.ID,
		Fonts:      opts.Fonts,
		Appearance: opts.Appearance,
		Host:       hostOpts,
	})
	if err != nil {
		return nil, err
	}
	size := opts.DefaultPanelSize
	if size.Width <= 0 {
		size.Width = 320
	}
	if size.Height <= 0 {
		size.Height = 48
	}
	win := ffi.GtkWindowNew()
	ffi.GtkWindowSetDecorated(win, 0)
	ffi.GtkWindowSetResizable(win, 0)
	ffi.GtkWidgetSetFocusable(win, 0)
	ffi.GtkWindowSetDefaultSize(win, int32(size.Width), int32(size.Height))
	ffi.GtkWindowSetChild(win, v.Handle())
	ffi.GtkWidgetSetVisible(win, 0)
	return &linuxKeyboardPanel{win: win, view: v, size: size}, nil
}

func (p *linuxKeyboardPanel) show(size driver.Size) {
	if p == nil || p.win == 0 {
		return
	}
	if size.Width > 0 {
		p.size.Width = size.Width
	}
	if size.Height > 0 {
		p.size.Height = size.Height
	}
	ffi.GtkWindowSetDefaultSize(p.win, int32(p.size.Width), int32(p.size.Height))
	ffi.GtkWidgetSetVisible(p.win, 1)
	p.visible = true
}

func (p *linuxKeyboardPanel) hide() {
	if p == nil || p.win == 0 || !p.visible {
		return
	}
	ffi.GtkWidgetSetVisible(p.win, 0)
	p.visible = false
}

func (p *linuxKeyboardPanel) close() {
	if p == nil {
		return
	}
	p.hide()
	if p.view != nil {
		p.view.Close()
		p.view = nil
	}
	if p.win != 0 {
		gtkWindowDestroy(p.win)
		p.win = 0
	}
}

type linuxKeyboardProxy struct {
	eng *linuxKeyboardEngine

	mu         sync.Mutex
	marked     string
	ctx        driver.KeyboardDocumentContext
	traits     driver.KeyboardTraits
	cursorRect driver.Bounds
	panelSize  driver.Size

	// Optional hooks overriding D-Bus signal emission in unit tests.
	emitPreedit    func(text string, cursorPos uint32, visible bool)
	emitForwardKey func(ev ibusForwardKey)
}

func (p *linuxKeyboardProxy) Mode() driver.KeyboardMode { return driver.KeyboardModePanel }

func (p *linuxKeyboardProxy) setContext(ctx driver.KeyboardDocumentContext) {
	p.mu.Lock()
	p.ctx = ctx
	p.mu.Unlock()
}

func (p *linuxKeyboardProxy) setTraits(tr driver.KeyboardTraits) {
	p.mu.Lock()
	p.traits = tr
	p.mu.Unlock()
}

func (p *linuxKeyboardProxy) setCursorRect(r driver.Bounds) {
	p.mu.Lock()
	p.cursorRect = r
	p.mu.Unlock()
}

func (p *linuxKeyboardProxy) emit(signal string, params uintptr) {
	p.eng.server.postMain(func() {
		var gerr uintptr
		ffi.GDbusConnectionEmitSignal(p.eng.server.bus, nil, cstr(p.eng.path), cstr(ibusEngineInterface), cstr(signal), params, &gerr)
		if gerr != 0 {
			ffi.GErrorFree(gerr)
		}
	})
}

func (p *linuxKeyboardProxy) InsertText(text string) {
	p.mu.Lock()
	p.marked = ""
	p.mu.Unlock()
	p.eng.server.postMain(func() {
		var gerr uintptr
		ffi.GDbusConnectionEmitSignal(p.eng.server.bus, nil, cstr(p.eng.path), cstr(ibusEngineInterface), cstr("HidePreeditText"), 0, &gerr)
		if gerr != 0 {
			ffi.GErrorFree(gerr)
			gerr = 0
		}
		v := ibusTextVariant(text)
		ffi.GDbusConnectionEmitSignal(p.eng.server.bus, nil, cstr(p.eng.path), cstr(ibusEngineInterface), cstr("CommitText"), ffi.GVariantNewTuple(&v, 1), &gerr)
		if gerr != 0 {
			ffi.GErrorFree(gerr)
		}
	})
}

func (p *linuxKeyboardProxy) DeleteBackward(count int) {
	p.eng.server.postMain(func() {
		args := []uintptr{ffi.GVariantNewInt32(int32(-count)), ffi.GVariantNewUint32(uint32(count))}
		var gerr uintptr
		ffi.GDbusConnectionEmitSignal(p.eng.server.bus, nil, cstr(p.eng.path), cstr(ibusEngineInterface), cstr("DeleteSurroundingText"), ffi.GVariantNewTuple(&args[0], 2), &gerr)
		if gerr != 0 {
			ffi.GErrorFree(gerr)
		}
	})
}

func (p *linuxKeyboardProxy) SetMarkedText(text string, selectedLocation, selectedLength int) {
	cursorPos := ibusMarkedCursorPos(text, selectedLocation, selectedLength)
	p.mu.Lock()
	p.marked = text
	p.mu.Unlock()
	if p.emitPreedit != nil {
		p.emitPreedit(text, cursorPos, text != "")
		return
	}
	p.eng.server.postMain(func() {
		var gerr uintptr
		if text == "" {
			ffi.GDbusConnectionEmitSignal(p.eng.server.bus, nil, cstr(p.eng.path), cstr(ibusEngineInterface), cstr("HidePreeditText"), 0, &gerr)
			if gerr != 0 {
				ffi.GErrorFree(gerr)
			}
			return
		}
		args := []uintptr{ibusTextVariant(text), ffi.GVariantNewUint32(cursorPos), ffi.GVariantNewBoolean(1)}
		ffi.GDbusConnectionEmitSignal(p.eng.server.bus, nil, cstr(p.eng.path), cstr(ibusEngineInterface), cstr("UpdatePreeditText"), ffi.GVariantNewTuple(&args[0], 3), &gerr)
		if gerr != 0 {
			ffi.GErrorFree(gerr)
		}
	})
}

func (p *linuxKeyboardProxy) UnmarkText() {
	p.mu.Lock()
	text := p.marked
	p.marked = ""
	p.mu.Unlock()
	if text != "" {
		p.InsertText(text)
		return
	}
	p.emit("HidePreeditText", 0)
}

func (p *linuxKeyboardProxy) AdjustCursor(offset int) {
	events := ibusAdjustCursorKeys(offset)
	if len(events) == 0 {
		return
	}
	if p.emitForwardKey != nil {
		for _, ev := range events {
			p.emitForwardKey(ev)
		}
		return
	}
	p.eng.server.postMain(func() {
		for _, ev := range events {
			args := []uintptr{
				ffi.GVariantNewUint32(ev.keyval),
				ffi.GVariantNewUint32(ev.keycode),
				ffi.GVariantNewUint32(ev.state),
			}
			var gerr uintptr
			ffi.GDbusConnectionEmitSignal(p.eng.server.bus, nil, cstr(p.eng.path), cstr(ibusEngineInterface), cstr("ForwardKeyEvent"), ffi.GVariantNewTuple(&args[0], 3), &gerr)
			if gerr != 0 {
				ffi.GErrorFree(gerr)
			}
		}
	})
}

func (p *linuxKeyboardProxy) DocumentContext() driver.KeyboardDocumentContext {
	p.mu.Lock()
	ctx := p.ctx
	p.mu.Unlock()
	return ctx
}

func (p *linuxKeyboardProxy) Traits() driver.KeyboardTraits {
	p.mu.Lock()
	tr := p.traits
	p.mu.Unlock()
	return tr
}

func (p *linuxKeyboardProxy) CursorRect() driver.Bounds {
	p.mu.Lock()
	r := p.cursorRect
	p.mu.Unlock()
	return r
}

func (p *linuxKeyboardProxy) SetHeight(driver.Points) {}

func (p *linuxKeyboardProxy) ShowPanel(size driver.Size) {
	p.mu.Lock()
	if size.Width > 0 {
		p.panelSize.Width = size.Width
	}
	if size.Height > 0 {
		p.panelSize.Height = size.Height
	}
	sz := p.panelSize
	p.mu.Unlock()
	p.eng.server.postMain(func() {
		if p.eng.panel != nil {
			p.eng.panel.show(sz)
		}
	})
}

func (p *linuxKeyboardProxy) HidePanel() {
	p.eng.server.postMain(func() {
		if p.eng.panel != nil {
			p.eng.panel.hide()
		}
	})
}

func (p *linuxKeyboardProxy) AdvanceToNextInputMode() {}

func (p *linuxKeyboardProxy) Dismiss() { p.HidePanel() }
