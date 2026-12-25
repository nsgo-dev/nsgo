//go:build windows && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"errors"
	"fmt"
	"image"
	"math"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
)

var (
	winUser32   = syscall.NewLazyDLL("user32.dll")
	winShcore   = syscall.NewLazyDLL("shcore.dll")
	winDwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	winKernel32 = syscall.NewLazyDLL("kernel32.dll")
	winOle32    = syscall.NewLazyDLL("ole32.dll")
	winCombase  = syscall.NewLazyDLL("combase.dll")
	winD3D11    = syscall.NewLazyDLL("d3d11.dll")

	procEnumDisplayMonitors      = winUser32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW          = winUser32.NewProc("GetMonitorInfoW")
	procMonitorFromWindow        = winUser32.NewProc("MonitorFromWindow")
	procEnumDisplayDevicesW      = winUser32.NewProc("EnumDisplayDevicesW")
	procEnumWindows              = winUser32.NewProc("EnumWindows")
	procIsWindow                 = winUser32.NewProc("IsWindow")
	procIsWindowVisible          = winUser32.NewProc("IsWindowVisible")
	procIsIconic                 = winUser32.NewProc("IsIconic")
	procGetWindowTextLengthW     = winUser32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW           = winUser32.NewProc("GetWindowTextW")
	procGetWindowThreadProcessID = winUser32.NewProc("GetWindowThreadProcessId")
	procGetWindowRect            = winUser32.NewProc("GetWindowRect")
	procGetWindowLongW           = winUser32.NewProc("GetWindowLongW")
	procGetShellWindow           = winUser32.NewProc("GetShellWindow")
	procGetActiveWindow          = winUser32.NewProc("GetActiveWindow")
	procGetForegroundWindow      = winUser32.NewProc("GetForegroundWindow")

	procGetDpiForMonitor           = winShcore.NewProc("GetDpiForMonitor")
	procDwmGetWindowAttribute      = winDwmapi.NewProc("DwmGetWindowAttribute")
	procOpenProcess                = winKernel32.NewProc("OpenProcess")
	procQueryFullProcessImageNameW = winKernel32.NewProc("QueryFullProcessImageNameW")
	procCloseHandle                = winKernel32.NewProc("CloseHandle")

	procCoIncrementMTAUsage    = winOle32.NewProc("CoIncrementMTAUsage")
	procRoInitialize           = winCombase.NewProc("RoInitialize")
	procRoGetActivationFactory = winCombase.NewProc("RoGetActivationFactory")
	procRoActivateInstance     = winCombase.NewProc("RoActivateInstance")
	procWindowsCreateString    = winCombase.NewProc("WindowsCreateString")
	procWindowsDeleteString    = winCombase.NewProc("WindowsDeleteString")

	procD3D11CreateDevice      = winD3D11.NewProc("D3D11CreateDevice")
	procCreateWinRTDirect3DDev = winD3D11.NewProc("CreateDirect3D11DeviceFromDXGIDevice")
)

type winGUID struct {
	a    uint32
	b, c uint16
	d    [8]byte
}

func parseWinGUID(s string) winGUID {
	hex := strings.ReplaceAll(s, "-", "")
	word := func(from, to int) uint64 {
		n, err := strconv.ParseUint(hex[from:to], 16, 64)
		if err != nil {
			panic("screencapture: bad GUID " + s)
		}
		return n
	}
	g := winGUID{a: uint32(word(0, 8)), b: uint16(word(8, 12)), c: uint16(word(12, 16))}
	for i := range g.d {
		g.d[i] = byte(word(16+2*i, 18+2*i))
	}
	return g
}

var (
	iidWinUnknown          = parseWinGUID("00000000-0000-0000-c000-000000000046")
	iidWinAgileObject      = parseWinGUID("94ea2b94-e9cc-49e0-c0ff-ee64ca8f5b90")
	iidWinAsyncInfo        = parseWinGUID("00000036-0000-0000-c000-000000000046")
	iidWinInitWithWindow   = parseWinGUID("3e68d4bd-7135-4d10-8018-9fb6d9f33fa1")
	iidWinDXGIDevice       = parseWinGUID("54ec77fa-1377-44e6-8c32-88fd5f44c84c")
	iidWinCaptureStatics   = parseWinGUID("2224a540-5974-49aa-b232-0882536f4cb5")
	iidWinCaptureInterop   = parseWinGUID("3628e81b-3cac-4c60-b7f4-23ce0e0c3356")
	iidWinCaptureItem      = parseWinGUID("79c3f95b-31f7-4ec2-a464-632ef5d30760")
	iidWinCapturePicker    = parseWinGUID("5a1711b3-ad79-4b4a-9336-1318fdde3539")
	iidWinCapturePoolStat2 = parseWinGUID("589b103f-6bbc-5df5-a991-02e28b3b66d5")
	iidWinCaptureSession2  = parseWinGUID("2c39ae40-7d2e-5044-804e-8b6799d4cf9e")
	iidWinCaptureClosable  = parseWinGUID("30d5a829-7fa4-4026-83bb-d75bae4ea99e")
	iidWinCaptureSurface   = parseWinGUID("a9b3d012-3df2-4ee3-b8d1-8695f457d3c1")
	iidWinD3D11Texture2D   = parseWinGUID("6f15aaf2-d208-4e89-9ab4-489535d34f9c")
	iidWinItemClosed       = parseWinGUID("e9c610c0-a68c-5bd9-8021-8589346eeee2")
	iidWinFrameArrived     = parseWinGUID("51a947f7-79cf-5a3e-a3a5-1289cfa6dfe8")
)

const (
	winSOK          = 0
	winENoInterface = 0x80004002
	winEAccessDen   = 0x80070005

	winCOMQueryInterface = 0
	winCOMAddRef         = 1
	winCOMRelease        = 2

	wgcSessionIsSupported  = 6 // IGraphicsCaptureSessionStatics::IsSupported
	wgcCreateForWindow     = 3 // IGraphicsCaptureItemInterop::CreateForWindow
	wgcCreateForMonitor    = 4 // IGraphicsCaptureItemInterop::CreateForMonitor
	wgcItemSize            = 7 // IGraphicsCaptureItem::get_Size
	wgcItemAddClosed       = 8 // IGraphicsCaptureItem::add_Closed
	wgcItemRemoveClosed    = 9 // IGraphicsCaptureItem::remove_Closed
	wgcInitWithWindow      = 3 // IInitializeWithWindow::Initialize
	wgcPickerPickSingle    = 6 // IGraphicsCapturePicker::PickSingleItemAsync
	wgcAsyncStatus         = 7 // IAsyncInfo::get_Status
	wgcAsyncErrorCode      = 8 // IAsyncInfo::get_ErrorCode
	wgcAsyncCancel         = 9 // IAsyncInfo::Cancel
	wgcAsyncClose          = 10
	wgcAsyncGetResults     = 8  // IAsyncOperation<T>::GetResults
	wgcPoolCreateFree      = 6  // IDirect3D11CaptureFramePoolStatics2::CreateFreeThreaded
	wgcPoolRecreate        = 6  // IDirect3D11CaptureFramePool::Recreate
	wgcPoolNextFrame       = 7  // IDirect3D11CaptureFramePool::TryGetNextFrame
	wgcPoolAddArrived      = 8  // IDirect3D11CaptureFramePool::add_FrameArrived
	wgcPoolRemoveArrived   = 9  // IDirect3D11CaptureFramePool::remove_FrameArrived
	wgcPoolCreateSession   = 10 // IDirect3D11CaptureFramePool::CreateCaptureSession
	wgcSessionStart        = 6  // IGraphicsCaptureSession::StartCapture
	wgcSessionSetCursor    = 7  // IGraphicsCaptureSession2::put_IsCursorCaptureEnabled
	wgcFrameSurface        = 6  // IDirect3D11CaptureFrame::get_Surface
	wgcFrameRelativeTime   = 7  // IDirect3D11CaptureFrame::get_SystemRelativeTime
	wgcFrameContentSize    = 8  // IDirect3D11CaptureFrame::get_ContentSize
	wgcClosableClose       = 6  // IClosable::Close
	wgcDxgiGetInterface    = 3  // IDirect3DDxgiInterfaceAccess::GetInterface
	wgcD3DCreateTexture2D  = 5  // ID3D11Device::CreateTexture2D
	wgcD3DImmediateContext = 40 // ID3D11Device::GetImmediateContext
	wgcTextureGetDesc      = 10 // ID3D11Texture2D::GetDesc
	wgcCtxMap              = 14 // ID3D11DeviceContext::Map
	wgcCtxUnmap            = 15 // ID3D11DeviceContext::Unmap
	wgcCtxCopyResource     = 47 // ID3D11DeviceContext::CopyResource

	wgcDXGIFormatBGRA      = 87
	wgcD3DDriverHardware   = 1
	wgcD3DDriverWARP       = 5
	wgcD3DCreateBGRADevice = 0x20
	wgcD3DSDKVersion       = 7
	wgcD3DUsageStaging     = 3
	wgcD3DCpuAccessRead    = 0x20000
	wgcD3DMapRead          = 1

	winAsyncStarted   = 0
	winAsyncCompleted = 1
	winAsyncCanceled  = 2
	winAsyncError     = 3

	winMonitorDefaultNear = 2
	winGWLExStyle         = ^uintptr(19) // -20 (GWL_EXSTYLE)
	winWSExToolWindow     = 0x00000080
	winDWMExtFrameBounds  = 9
	winDWMCloaked         = 14
	winProcQueryLimited   = 0x1000
)

type winCOM struct{ vtbl *[128]uintptr }

//go:uintptrescapes
func (o *winCOM) call(method int, args ...uintptr) uintptr {
	var buf [12]uintptr
	all := append(buf[:0], uintptr(unsafe.Pointer(o)))
	r, _, _ := syscall.SyscallN(o.vtbl[method], append(all, args...)...)
	return r
}

func (o *winCOM) release() {
	if o != nil {
		o.call(winCOMRelease)
	}
}

func (o *winCOM) query(iid *winGUID) *winCOM {
	var out *winCOM
	if winFailed(o.call(winCOMQueryInterface, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))) {
		return nil
	}
	return out
}

func (o *winCOM) ptr() uintptr { return uintptr(unsafe.Pointer(o)) }

func winFailed(hr uintptr) bool { return int32(hr) < 0 }

func winHRError(what string, hr uintptr) error {
	code := uint32(hr)
	if code == winEAccessDen {
		return fmt.Errorf("%w: %s (0x%08x)", ErrDenied, what, code)
	}
	return fmt.Errorf("screencapture: %s (HRESULT 0x%08x)", what, code)
}

func winHString(s string) uintptr {
	u := utf16.Encode([]rune(s))
	if len(u) == 0 {
		return 0
	}
	var h uintptr
	procWindowsCreateString.Call(uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)), uintptr(unsafe.Pointer(&h)))
	return h
}

func winDeleteHString(h uintptr) {
	if h != 0 {
		procWindowsDeleteString.Call(h)
	}
}

func winActivationFactory(name string, iid *winGUID) *winCOM {
	h := winHString(name)
	defer winDeleteHString(h)
	var f *winCOM
	if hr, _, _ := procRoGetActivationFactory.Call(h, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&f))); winFailed(hr) {
		return nil
	}
	return f
}

func winActivateInstance(name string) (*winCOM, uintptr) {
	h := winHString(name)
	defer winDeleteHString(h)
	var inst *winCOM
	hr, _, _ := procRoActivateInstance.Call(h, uintptr(unsafe.Pointer(&inst)))
	if winFailed(hr) {
		return nil, hr
	}
	return inst, hr
}

func winCloseObject(o *winCOM) {
	if o == nil {
		return
	}
	if cl := o.query(&iidWinCaptureClosable); cl != nil {
		cl.call(wgcClosableClose)
		cl.release()
	}
	o.release()
}

// Process-lifetime MTA usage cookie (CoIncrementMTAUsage) keeps the MTA alive
// across capture sessions so streaming capture threads never tear down the
// apartment via RoUninitialize during Stop (#2831).
var winMTA struct {
	once   sync.Once
	ok     bool
	cookie uintptr
}

func ensureWinMTA() bool {
	winMTA.once.Do(func() {
		if err := procCoIncrementMTAUsage.Find(); err == nil {
			hr, _, _ := procCoIncrementMTAUsage.Call(uintptr(unsafe.Pointer(&winMTA.cookie)))
			if !winFailed(hr) {
				winMTA.ok = true
				return
			}
		}
		if err := procRoInitialize.Find(); err == nil {
			const roInitMultiThreaded = 1
			hr, _, _ := procRoInitialize.Call(roInitMultiThreaded)
			// S_OK, S_FALSE, or RPC_E_CHANGED_MODE all mean COM/WinRT is initialized.
			if !winFailed(hr) || uint32(hr) == 0x80010106 {
				winMTA.ok = true
			}
		}
	})
	return winMTA.ok
}

var winSupport struct {
	once sync.Once
	ok   bool
}

func winWGCSupported() bool {
	winSupport.once.Do(func() {
		if !ensureWinMTA() {
			return
		}
		if err := procCreateWinRTDirect3DDev.Find(); err != nil {
			return
		}
		statics := winActivationFactory("Windows.Graphics.Capture.GraphicsCaptureSession", &iidWinCaptureStatics)
		if statics == nil {
			return
		}
		defer statics.release()
		var supported byte
		if hr := statics.call(wgcSessionIsSupported, uintptr(unsafe.Pointer(&supported))); winFailed(hr) || supported == 0 {
			return
		}
		interop := winActivationFactory("Windows.Graphics.Capture.GraphicsCaptureItem", &iidWinCaptureInterop)
		if interop == nil {
			return
		}
		interop.release()
		winSupport.ok = true
	})
	return winSupport.ok
}

// Agile WinRT event handler COM object using a single package-level vtable so
// Go's finite syscall.NewCallback pool is never exhausted across sessions.
type winEventHandler struct {
	vtbl   *[4]uintptr
	refs   int32
	iid    *winGUID
	invoke func()
}

var (
	winEventVtbl = [4]uintptr{
		syscall.NewCallback(winEventQueryInterface),
		syscall.NewCallback(winEventAddRef),
		syscall.NewCallback(winEventRelease),
		syscall.NewCallback(winEventInvoke),
	}
	winEventHandlersMu sync.Mutex
	winEventHandlers   = map[*winEventHandler]struct{}{}
)

func newWinEventHandler(iid *winGUID, invoke func()) *winEventHandler {
	h := &winEventHandler{vtbl: &winEventVtbl, refs: 1, iid: iid, invoke: invoke}
	winEventHandlersMu.Lock()
	winEventHandlers[h] = struct{}{}
	winEventHandlersMu.Unlock()
	return h
}

func (h *winEventHandler) ptr() uintptr { return uintptr(unsafe.Pointer(h)) }
func (h *winEventHandler) release()     { winEventRelease(h) }

func winEventQueryInterface(h *winEventHandler, iid *winGUID, out *unsafe.Pointer) uintptr {
	if *iid == iidWinUnknown || *iid == *h.iid || *iid == iidWinAgileObject {
		*out = unsafe.Pointer(h)
		winEventAddRef(h)
		return winSOK
	}
	*out = nil
	return winENoInterface
}

func winEventAddRef(h *winEventHandler) uintptr {
	winEventHandlersMu.Lock()
	defer winEventHandlersMu.Unlock()
	h.refs++
	return uintptr(h.refs)
}

func winEventRelease(h *winEventHandler) uintptr {
	winEventHandlersMu.Lock()
	defer winEventHandlersMu.Unlock()
	if h.refs--; h.refs == 0 {
		delete(winEventHandlers, h)
	}
	return uintptr(h.refs)
}

func winEventInvoke(h *winEventHandler, _, _ uintptr) uintptr {
	if h.invoke != nil {
		h.invoke()
	}
	return winSOK
}

// Win32 monitor & window geometry structs.
type winRect struct {
	Left, Top, Right, Bottom int32
}

type winSizeInt32 struct {
	Width, Height int32
}

type winMonitorInfoEx struct {
	Size    uint32
	Monitor winRect
	Work    winRect
	Flags   uint32
	Device  [32]uint16
}

type winDisplayDeviceW struct {
	Size         uint32
	DeviceName   [32]uint16
	DeviceString [128]uint16
	StateFlags   uint32
	DeviceID     [128]uint16
	DeviceKey    [128]uint16
}

type winFoundMonitor struct {
	handle uintptr
	info   winMonitorInfoEx
}

type winDisplayEntry struct {
	handle  uintptr
	info    winMonitorInfoEx
	scale   float64
	origin  core.Point
	display Display
}

var winMonitorsState struct {
	mu   sync.Mutex
	list []winFoundMonitor
}

var winMonitorEnumCB = syscall.NewCallback(func(mon, _, _, _ uintptr) uintptr {
	var info winMonitorInfoEx
	info.Size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&info))); ok != 0 {
		winMonitorsState.list = append(winMonitorsState.list, winFoundMonitor{handle: mon, info: info})
	}
	return 1
})

func winMonitorID(handle uintptr, device [32]uint16) DisplayID {
	if id := syscall.UTF16ToString(device[:]); id != "" {
		return DisplayID(id)
	}
	return DisplayID(fmt.Sprintf("%x", handle))
}

func winMonitorFriendlyName(device [32]uint16, fallback string) string {
	var dd winDisplayDeviceW
	dd.Size = uint32(unsafe.Sizeof(dd))
	if ok, _, _ := procEnumDisplayDevicesW.Call(uintptr(unsafe.Pointer(&device[0])), 0, uintptr(unsafe.Pointer(&dd)), 0); ok != 0 {
		if s := strings.TrimSpace(syscall.UTF16ToString(dd.DeviceString[:])); s != "" {
			return s
		}
	}
	return fallback
}

func enumerateWinDisplays() []winDisplayEntry {
	winMonitorsState.mu.Lock()
	winMonitorsState.list = nil
	procEnumDisplayMonitors.Call(0, 0, winMonitorEnumCB, 0)
	raw := winMonitorsState.list
	winMonitorsState.list = nil
	winMonitorsState.mu.Unlock()

	if len(raw) == 0 {
		return nil
	}
	scales := make([]float64, len(raw))
	hasDPI := procGetDpiForMonitor.Find() == nil
	for i, m := range raw {
		scales[i] = 1
		if hasDPI {
			var dpiX, dpiY uint32
			if r, _, _ := procGetDpiForMonitor.Call(m.handle, 0, uintptr(unsafe.Pointer(&dpiX)), uintptr(unsafe.Pointer(&dpiY))); r == 0 && dpiX > 0 {
				scales[i] = float64(dpiX) / 96.0
			}
		}
	}

	primary := 0
	for i := range raw {
		if raw[i].info.Flags&1 != 0 {
			primary = i
			break
		}
	}
	base := raw[primary].info.Monitor
	least := scales[0]
	for _, s := range scales[1:] {
		if s < least {
			least = s
		}
	}

	out := make([]winDisplayEntry, 0, len(raw))
	for i, m := range raw {
		sc := scales[i]
		origin := core.Point{
			X: core.Points(float64(m.info.Monitor.Left-base.Left) / least),
			Y: core.Points(float64(m.info.Monitor.Top-base.Top) / least),
		}
		id := winMonitorID(m.handle, m.info.Device)
		name := winMonitorFriendlyName(m.info.Device, string(id))
		frame := core.Bounds{
			Origin: origin,
			Size: core.Size{
				Width:  core.Points(float64(m.info.Monitor.Right-m.info.Monitor.Left) / sc),
				Height: core.Points(float64(m.info.Monitor.Bottom-m.info.Monitor.Top) / sc),
			},
		}
		out = append(out, winDisplayEntry{
			handle: m.handle,
			info:   m.info,
			scale:  sc,
			origin: origin,
			display: Display{
				ID:    id,
				Name:  name,
				Frame: frame,
				Scale: float32(sc),
				Main:  m.info.Flags&1 != 0,
			},
		})
	}
	return out
}

func winRectToLogical(r winRect, mon uintptr, displays []winDisplayEntry) (core.Bounds, float64) {
	for _, d := range displays {
		if d.handle == mon {
			return core.Bounds{
				Origin: core.Point{
					X: d.origin.X + core.Points(float64(r.Left-d.info.Monitor.Left)/d.scale),
					Y: d.origin.Y + core.Points(float64(r.Top-d.info.Monitor.Top)/d.scale),
				},
				Size: core.Size{
					Width:  core.Points(float64(r.Right-r.Left) / d.scale),
					Height: core.Points(float64(r.Bottom-r.Top) / d.scale),
				},
			}, d.scale
		}
	}
	return core.Bounds{
		Origin: core.Point{X: core.Points(r.Left), Y: core.Points(r.Top)},
		Size:   core.Size{Width: core.Points(r.Right - r.Left), Height: core.Points(r.Bottom - r.Top)},
	}, 1
}

var winWindowsState struct {
	mu       sync.Mutex
	shell    uintptr
	displays []winDisplayEntry
	list     []Window
}

var winWindowEnumCB = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
	if hwnd == 0 || hwnd == winWindowsState.shell {
		return 1
	}
	if vis, _, _ := procIsWindowVisible.Call(hwnd); vis == 0 {
		return 1
	}
	exStyle, _, _ := procGetWindowLongW.Call(hwnd, winGWLExStyle)
	if exStyle&winWSExToolWindow != 0 {
		return 1
	}
	if procDwmGetWindowAttribute.Find() == nil {
		var cloaked uint32
		if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, winDWMCloaked, uintptr(unsafe.Pointer(&cloaked)), unsafe.Sizeof(cloaked)); !winFailed(hr) && cloaked != 0 {
			return 1
		}
	}
	var rect winRect
	gotRect := false
	if procDwmGetWindowAttribute.Find() == nil {
		if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, winDWMExtFrameBounds, uintptr(unsafe.Pointer(&rect)), unsafe.Sizeof(rect)); !winFailed(hr) {
			gotRect = true
		}
	}
	if !gotRect {
		if ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rect))); ok == 0 {
			return 1
		}
	}
	if rect.Right <= rect.Left || rect.Bottom <= rect.Top {
		return 1
	}
	title := winWindowTitle(hwnd)
	var pid uint32
	procGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	appName := winProcessName(pid)
	if title == "" && appName == "" {
		return 1
	}
	mon, _, _ := procMonitorFromWindow.Call(hwnd, winMonitorDefaultNear)
	frame, _ := winRectToLogical(rect, mon, winWindowsState.displays)
	iconic, _, _ := procIsIconic.Call(hwnd)
	winWindowsState.list = append(winWindowsState.list, Window{
		ID:       WindowID(hwnd),
		Title:    title,
		AppName:  appName,
		PID:      int(pid),
		Frame:    frame,
		OnScreen: iconic == 0,
	})
	return 1
})

func winWindowTitle(hwnd uintptr) string {
	n, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	copied, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if copied == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:copied])
}

func winProcessName(pid uint32) string {
	if pid == 0 {
		return ""
	}
	h, _, _ := procOpenProcess.Call(winProcQueryLimited, 0, uintptr(pid))
	if h == 0 {
		return ""
	}
	defer procCloseHandle.Call(h)
	buf := make([]uint16, 512)
	size := uint32(len(buf))
	if ok, _, _ := procQueryFullProcessImageNameW.Call(h, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size))); ok == 0 || size == 0 {
		return ""
	}
	base := filepath.Base(syscall.UTF16ToString(buf[:size]))
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func platformSupported() bool {
	return winWGCSupported()
}

func platformDisplays(done func([]Display, error)) {
	if !winWGCSupported() {
		done(nil, ErrUnsupported)
		return
	}
	go func() {
		entries := enumerateWinDisplays()
		out := make([]Display, len(entries))
		for i, e := range entries {
			out[i] = e.display
		}
		done(out, nil)
	}()
}

func platformWindows(done func([]Window, error)) {
	if !winWGCSupported() {
		done(nil, ErrUnsupported)
		return
	}
	go func() {
		displays := enumerateWinDisplays()
		shell, _, _ := procGetShellWindow.Call()
		winWindowsState.mu.Lock()
		winWindowsState.shell = shell
		winWindowsState.displays = displays
		winWindowsState.list = nil
		procEnumWindows.Call(winWindowEnumCB, 0)
		out := winWindowsState.list
		winWindowsState.list = nil
		winWindowsState.displays = nil
		winWindowsState.mu.Unlock()
		done(out, nil)
	}()
}

func platformFrames(o Options, frame func(Frame), done func(error)) (stop func()) {
	if !winWGCSupported() {
		done(ErrUnsupported)
		return func() {}
	}
	stopCh := make(chan struct{})
	var stopOnce sync.Once
	stop = func() {
		stopOnce.Do(func() { close(stopCh) })
	}

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if !ensureWinMTA() {
			done(ErrUnsupported)
			return
		}

		var (
			item        *winCOM
			targetScale = 1.0
		)
		interop := winActivationFactory("Windows.Graphics.Capture.GraphicsCaptureItem", &iidWinCaptureInterop)
		if interop == nil {
			done(ErrUnsupported)
			return
		}
		defer interop.release()

		if o.Window != 0 {
			hwnd := uintptr(o.Window)
			if ok, _, _ := procIsWindow.Call(hwnd); ok == 0 {
				done(fmt.Errorf("%w: window %d", ErrNotFound, o.Window))
				return
			}
			displays := enumerateWinDisplays()
			mon, _, _ := procMonitorFromWindow.Call(hwnd, winMonitorDefaultNear)
			for _, d := range displays {
				if d.handle == mon {
					targetScale = d.scale
					break
				}
			}
			hr := interop.call(wgcCreateForWindow, hwnd, uintptr(unsafe.Pointer(&iidWinCaptureItem)), uintptr(unsafe.Pointer(&item)))
			if winFailed(hr) || item == nil {
				done(fmt.Errorf("%w: window %d", ErrNotFound, o.Window))
				return
			}
		} else {
			displays := enumerateWinDisplays()
			var targetHandle uintptr
			for _, d := range displays {
				if d.display.ID == o.Display {
					targetHandle = d.handle
					targetScale = d.scale
					break
				}
			}
			if targetHandle == 0 {
				done(fmt.Errorf("%w: display %q", ErrNotFound, o.Display))
				return
			}
			hr := interop.call(wgcCreateForMonitor, targetHandle, uintptr(unsafe.Pointer(&iidWinCaptureItem)), uintptr(unsafe.Pointer(&item)))
			if winFailed(hr) || item == nil {
				done(winHRError("CreateForMonitor", hr))
				return
			}
		}
		defer item.release()

		runWinCaptureSession(item, targetScale, o.Region, o.Width, o.Height, o.FPS, o.Cursor, frame, done, stopCh)
	}()

	return stop
}

func platformPickFrames(cx *core.Scope, o PickOptions, frame func(Frame), audio func(AudioFrame), done func(error)) (stop func()) {
	if !winWGCSupported() {
		done(ErrUnsupported)
		return func() {}
	}
	var ownerHWND uintptr
	if cx != nil {
		ownerHWND = core.Untracked(cx, func() uintptr {
			if h, ok := cx.Env().NativeWindow(); ok && h.Kind == core.NativeHandleWin32 {
				return h.Handle
			}
			return 0
		})
	}
	if ownerHWND == 0 {
		ownerHWND, _, _ = procGetActiveWindow.Call()
	}
	if ownerHWND == 0 {
		ownerHWND, _, _ = procGetForegroundWindow.Call()
	}

	stopCh := make(chan struct{})
	var stopOnce sync.Once
	stop = func() {
		stopOnce.Do(func() { close(stopCh) })
	}

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if !ensureWinMTA() {
			done(ErrUnsupported)
			return
		}

		picker, hr := winActivateInstance("Windows.Graphics.Capture.GraphicsCapturePicker")
		if picker == nil {
			done(winHRError("activate GraphicsCapturePicker", hr))
			return
		}
		defer picker.release()

		if ownerHWND != 0 {
			if initWin := picker.query(&iidWinInitWithWindow); initWin != nil {
				initWin.call(wgcInitWithWindow, ownerHWND)
				initWin.release()
			}
		}

		ipicker := picker.query(&iidWinCapturePicker)
		if ipicker == nil {
			done(ErrUnsupported)
			return
		}
		defer ipicker.release()

		var asyncOp *winCOM
		if hr := ipicker.call(wgcPickerPickSingle, uintptr(unsafe.Pointer(&asyncOp))); winFailed(hr) || asyncOp == nil {
			done(winHRError("PickSingleItemAsync", hr))
			return
		}
		defer asyncOp.release()

		asyncInfo := asyncOp.query(&iidWinAsyncInfo)
		if asyncInfo == nil {
			done(errors.New("screencapture: picker async info unavailable"))
			return
		}
		defer func() {
			asyncInfo.call(wgcAsyncClose)
			asyncInfo.release()
		}()

		ticker := time.NewTicker(15 * time.Millisecond)
		defer ticker.Stop()
		for {
			var status uint32
			if hr := asyncInfo.call(wgcAsyncStatus, uintptr(unsafe.Pointer(&status))); winFailed(hr) {
				done(winHRError("picker status", hr))
				return
			}
			switch status {
			case winAsyncCompleted:
				var item *winCOM
				if hr := asyncOp.call(wgcAsyncGetResults, uintptr(unsafe.Pointer(&item))); winFailed(hr) {
					done(winHRError("picker GetResults", hr))
					return
				}
				if item == nil {
					done(ErrCancelled)
					return
				}
				defer item.release()
				var audioDone <-chan struct{}
				audioStop := make(chan struct{})
				if o.Audio && audio != nil {
					audioDone = startWinSystemAudio(o.ExcludeSelf, audio, audioStop)
				}
				stopAudio := sync.OnceFunc(func() {
					close(audioStop)
					if audioDone != nil {
						<-audioDone
					}
				})
				runWinCaptureSession(item, 1, image.Rectangle{}, o.Width, o.Height, o.FPS, o.Cursor, frame, func(err error) {
					stopAudio()
					done(err)
				}, stopCh)
				stopAudio()
				return
			case winAsyncCanceled:
				done(ErrCancelled)
				return
			case winAsyncError:
				var errHR int32
				asyncInfo.call(wgcAsyncErrorCode, uintptr(unsafe.Pointer(&errHR)))
				done(winHRError("picker failed", uintptr(errHR)))
				return
			}
			select {
			case <-stopCh:
				asyncInfo.call(wgcAsyncCancel)
				done(nil)
				return
			case <-ticker.C:
			}
		}
	}()

	return stop
}

type winTexture2DDesc struct {
	width, height, mipLevels, arraySize uint32
	format                              uint32
	sampleCount, sampleQuality          uint32
	usage, bindFlags, cpuAccess, misc   uint32
}

func createWinD3D11Device() (*winCOM, error) {
	for _, driverType := range []uintptr{wgcD3DDriverHardware, wgcD3DDriverWARP} {
		var dev *winCOM
		hr, _, _ := procD3D11CreateDevice.Call(
			0, driverType, 0, wgcD3DCreateBGRADevice,
			0, 0, wgcD3DSDKVersion,
			uintptr(unsafe.Pointer(&dev)), 0, 0,
		)
		if !winFailed(hr) && dev != nil {
			return dev, nil
		}
	}
	return nil, errors.New("screencapture: failed to create Direct3D 11 device")
}

func packWinSizeInt32(s winSizeInt32) uint64 {
	return uint64(uint32(s.Width)) | uint64(uint32(s.Height))<<32
}

func runWinCaptureSession(
	item *winCOM,
	targetScale float64,
	region image.Rectangle,
	outW, outH, fps int,
	cursor bool,
	onFrame func(Frame),
	done func(error),
	stopCh <-chan struct{},
) {
	var itemSize winSizeInt32
	if hr := item.call(wgcItemSize, uintptr(unsafe.Pointer(&itemSize))); winFailed(hr) || itemSize.Width <= 0 || itemSize.Height <= 0 {
		done(fmt.Errorf("%w: capture item has empty size", ErrInvalidOptions))
		return
	}

	var pixelCrop image.Rectangle
	if region != (image.Rectangle{}) {
		if targetScale <= 0 {
			targetScale = 1
		}
		pixelCrop = image.Rect(
			int(math.Round(float64(region.Min.X)*targetScale)),
			int(math.Round(float64(region.Min.Y)*targetScale)),
			int(math.Round(float64(region.Max.X)*targetScale)),
			int(math.Round(float64(region.Max.Y)*targetScale)),
		)
		bounds := image.Rect(0, 0, int(itemSize.Width), int(itemSize.Height))
		if pixelCrop.Intersect(bounds).Empty() {
			done(fmt.Errorf("%w: Region lies outside target bounds", ErrInvalidOptions))
			return
		}
	}

	device, err := createWinD3D11Device()
	if err != nil {
		done(err)
		return
	}
	defer device.release()

	var context *winCOM
	device.call(wgcD3DImmediateContext, uintptr(unsafe.Pointer(&context)))
	if context == nil {
		done(errors.New("screencapture: missing Direct3D 11 immediate context"))
		return
	}
	defer context.release()

	dxgi := device.query(&iidWinDXGIDevice)
	if dxgi == nil {
		done(errors.New("screencapture: missing DXGI device"))
		return
	}
	defer dxgi.release()

	var winrtDev *winCOM
	if hr, _, _ := procCreateWinRTDirect3DDev.Call(dxgi.ptr(), uintptr(unsafe.Pointer(&winrtDev))); winFailed(hr) || winrtDev == nil {
		done(winHRError("CreateDirect3D11DeviceFromDXGIDevice", hr))
		return
	}
	defer winrtDev.release()

	poolStatics := winActivationFactory("Windows.Graphics.Capture.Direct3D11CaptureFramePool", &iidWinCapturePoolStat2)
	if poolStatics == nil {
		done(errors.New("screencapture: Direct3D11CaptureFramePool unavailable"))
		return
	}
	defer poolStatics.release()

	poolSize := itemSize
	var pool *winCOM
	var poolHR uintptr
	if unsafe.Sizeof(uintptr(0)) == 8 {
		poolHR = poolStatics.call(wgcPoolCreateFree, winrtDev.ptr(), wgcDXGIFormatBGRA, 2, uintptr(packWinSizeInt32(poolSize)), uintptr(unsafe.Pointer(&pool)))
	} else {
		poolHR = poolStatics.call(wgcPoolCreateFree, winrtDev.ptr(), wgcDXGIFormatBGRA, 2, uintptr(uint32(poolSize.Width)), uintptr(uint32(poolSize.Height)), uintptr(unsafe.Pointer(&pool)))
	}
	if winFailed(poolHR) || pool == nil {
		done(winHRError("CreateFreeThreaded", poolHR))
		return
	}
	defer winCloseObject(pool)

	frameCh := make(chan struct{}, 1)
	arrivedHandler := newWinEventHandler(&iidWinFrameArrived, func() {
		select {
		case frameCh <- struct{}{}:
		default:
		}
	})
	defer arrivedHandler.release()
	var arrivedToken int64
	if !winFailed(pool.call(wgcPoolAddArrived, arrivedHandler.ptr(), uintptr(unsafe.Pointer(&arrivedToken)))) {
		defer func(tok uint64) {
			if unsafe.Sizeof(uintptr(0)) == 8 {
				pool.call(wgcPoolRemoveArrived, uintptr(tok))
			} else {
				pool.call(wgcPoolRemoveArrived, uintptr(uint32(tok)), uintptr(uint32(tok>>32)))
			}
		}(uint64(arrivedToken))
	}

	closedCh := make(chan struct{})
	var closeOnce sync.Once
	closedHandler := newWinEventHandler(&iidWinItemClosed, func() {
		closeOnce.Do(func() { close(closedCh) })
	})
	defer closedHandler.release()
	var closedToken int64
	if !winFailed(item.call(wgcItemAddClosed, closedHandler.ptr(), uintptr(unsafe.Pointer(&closedToken)))) {
		defer func(tok uint64) {
			if unsafe.Sizeof(uintptr(0)) == 8 {
				item.call(wgcItemRemoveClosed, uintptr(tok))
			} else {
				item.call(wgcItemRemoveClosed, uintptr(uint32(tok)), uintptr(uint32(tok>>32)))
			}
		}(uint64(closedToken))
	}

	var session *winCOM
	if hr := pool.call(wgcPoolCreateSession, item.ptr(), uintptr(unsafe.Pointer(&session))); winFailed(hr) || session == nil {
		done(winHRError("CreateCaptureSession", hr))
		return
	}
	defer winCloseObject(session)

	if s2 := session.query(&iidWinCaptureSession2); s2 != nil {
		var cur uintptr
		if cursor {
			cur = 1
		}
		s2.call(wgcSessionSetCursor, cur)
		s2.release()
	}

	if hr := session.call(wgcSessionStart); winFailed(hr) {
		done(winHRError("StartCapture", hr))
		return
	}

	if fps <= 0 {
		fps = defaultFPS
	}
	minStep := time.Second / time.Duration(fps)

	var (
		staging      *winCOM
		stagingW     uint32
		stagingH     uint32
		stagingFmt   uint32
		hasFirstPTS  bool
		firstPTS     time.Duration
		lastEmitTime time.Time
	)
	defer func() {
		if staging != nil {
			staging.release()
		}
	}()

	drainFrames := func() {
		var latest *winCOM
		for {
			var next *winCOM
			if hr := pool.call(wgcPoolNextFrame, uintptr(unsafe.Pointer(&next))); winFailed(hr) || next == nil {
				break
			}
			if latest != nil {
				winCloseObject(latest)
			}
			latest = next
		}
		if latest == nil {
			return
		}
		defer winCloseObject(latest)

		var contentSize winSizeInt32
		if hr := latest.call(wgcFrameContentSize, uintptr(unsafe.Pointer(&contentSize))); winFailed(hr) || contentSize.Width <= 0 || contentSize.Height <= 0 {
			return
		}
		if contentSize != poolSize {
			poolSize = contentSize
			if unsafe.Sizeof(uintptr(0)) == 8 {
				pool.call(wgcPoolRecreate, winrtDev.ptr(), wgcDXGIFormatBGRA, 2, uintptr(packWinSizeInt32(poolSize)))
			} else {
				pool.call(wgcPoolRecreate, winrtDev.ptr(), wgcDXGIFormatBGRA, 2, uintptr(uint32(poolSize.Width)), uintptr(uint32(poolSize.Height)))
			}
		}

		now := time.Now()
		if !lastEmitTime.IsZero() && now.Sub(lastEmitTime) < minStep {
			return
		}

		var relTicks int64
		latest.call(wgcFrameRelativeTime, uintptr(unsafe.Pointer(&relTicks)))
		pts := time.Duration(relTicks) * 100
		var ts time.Duration
		if !hasFirstPTS {
			hasFirstPTS = true
			firstPTS = pts
		} else if pts > firstPTS {
			ts = pts - firstPTS
		}

		var surface *winCOM
		if hr := latest.call(wgcFrameSurface, uintptr(unsafe.Pointer(&surface))); winFailed(hr) || surface == nil {
			return
		}
		defer surface.release()

		access := surface.query(&iidWinCaptureSurface)
		if access == nil {
			return
		}
		defer access.release()

		var texture *winCOM
		if hr := access.call(wgcDxgiGetInterface, uintptr(unsafe.Pointer(&iidWinD3D11Texture2D)), uintptr(unsafe.Pointer(&texture))); winFailed(hr) || texture == nil {
			return
		}
		defer texture.release()

		var desc winTexture2DDesc
		texture.call(wgcTextureGetDesc, uintptr(unsafe.Pointer(&desc)))
		if desc.width == 0 || desc.height == 0 {
			return
		}
		if staging == nil || stagingW != desc.width || stagingH != desc.height || stagingFmt != desc.format {
			if staging != nil {
				staging.release()
				staging = nil
			}
			sdesc := desc
			sdesc.usage = wgcD3DUsageStaging
			sdesc.bindFlags = 0
			sdesc.cpuAccess = wgcD3DCpuAccessRead
			sdesc.misc = 0
			if hr := device.call(wgcD3DCreateTexture2D, uintptr(unsafe.Pointer(&sdesc)), 0, uintptr(unsafe.Pointer(&staging))); winFailed(hr) || staging == nil {
				return
			}
			stagingW, stagingH, stagingFmt = desc.width, desc.height, desc.format
		}

		context.call(wgcCtxCopyResource, staging.ptr(), texture.ptr())
		var mapped struct {
			bits                 *byte
			rowPitch, depthPitch uint32
		}
		if hr := context.call(wgcCtxMap, staging.ptr(), 0, wgcD3DMapRead, 0, uintptr(unsafe.Pointer(&mapped))); winFailed(hr) || mapped.bits == nil {
			return
		}
		srcW := min(int(desc.width), int(contentSize.Width))
		srcH := min(int(desc.height), int(contentSize.Height))
		srcStride := int(mapped.rowPitch)
		var pixels []byte
		var stride, fw, fh int
		if srcW > 0 && srcH > 0 && srcStride >= srcW*4 {
			raw := unsafe.Slice(mapped.bits, srcStride*srcH)
			pixels, stride, fw, fh = copyAndScaleBGRA(raw, srcStride, srcW, srcH, pixelCrop, outW, outH)
		}
		context.call(wgcCtxUnmap, staging.ptr(), 0)

		if len(pixels) == 0 {
			return
		}
		lastEmitTime = now
		onFrame(Frame{
			Pixels:    pixels,
			Stride:    stride,
			Width:     fw,
			Height:    fh,
			Timestamp: ts,
		})
	}

	poll := time.NewTicker(max(minStep, 16*time.Millisecond))
	defer poll.Stop()

	for {
		select {
		case <-stopCh:
			done(nil)
			return
		case <-closedCh:
			done(ErrInterrupted)
			return
		case <-frameCh:
			drainFrames()
		case <-poll.C:
			drainFrames()
		}
	}
}

func platformRecord(_ string, _ Options, done func(Recording, error)) (stop func()) {
	done(Recording{}, ErrUnsupported)
	return func() {}
}
