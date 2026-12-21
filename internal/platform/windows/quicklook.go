//go:build windows

package windows

import (
	"errors"
	"path/filepath"
	"slices"
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// Windows' registered preview handlers, hosted out of process by COM's preview surrogate, render into a native window the app supplies.
var (
	iidPreviewHandler = parseGUID("8895B1C6-B41F-4C1C-A562-0D564250836F")
	iidPreviewStream  = parseGUID("B824B49D-22AC-4161-AC8A-9916E8FA3F7F")
	iidPreviewItem    = parseGUID("7F73BE3F-FB79-493C-A6C7-7EE14E245841")
	iidPreviewFile    = parseGUID("B7D14566-0509-4CCE-A71F-0A554233BD9B")
)

// filePreviewHandler creates and initializes the handler registered for path. Stream initialization is preferred, as Microsoft's host contract requires; item and file initializers support the other native handlers.
func filePreviewHandler(path string, frame *previewFrame) (*comObject, error) {
	const assocShellExtension = 16
	var class [128]uint16
	n := uint32(len(class))
	hr := ffi.AssocQueryStringW(0, assocShellExtension, wide(filepath.Ext(path)), wide("{8895B1C6-B41F-4C1C-A562-0D564250836F}"), &class[0], &n)
	if failed(hr) {
		return nil, hresultError("find the file's preview handler", hr)
	}
	var clsid guid
	hr = ffi.CLSIDFromString(&class[0], unsafe.Pointer(&clsid))
	if failed(hr) {
		return nil, hresultError("read the preview handler's class", hr)
	}
	var handler *comObject
	hr = ffi.CoCreateInstance(unsafe.Pointer(&clsid), 0, clsctxLocalServer, unsafe.Pointer(&iidPreviewHandler), unsafe.Pointer(&handler))
	if failed(hr) {
		return nil, hresultError("create the preview handler", hr)
	}
	if site := handler.query(&iidObjectWithSite); site != nil {
		hr = ffi.ObjectWithSiteSetSite(site.ptr(), frame.ptr())
		site.release()
		if failed(hr) {
			releasePreviewHandler(handler)
			return nil, hresultError("set the preview handler's site", hr)
		}
	} else {
		handler.release()
		return nil, errors.New("the preview handler has no host site")
	}
	if err := initializePreview(handler, path); err != nil {
		releasePreviewHandler(handler)
		return nil, err
	}
	return handler, nil
}

func initializePreview(handler *comObject, path string) error {
	if init := handler.query(&iidPreviewStream); init != nil {
		defer init.release()
		var stream *comObject
		const readShared, normalFile = 0x40, 0x80
		hr := ffi.SHCreateStreamOnFileEx(wide(path), readShared, normalFile, 0, 0, unsafe.Pointer(&stream))
		if failed(hr) {
			return hresultError("open the preview's stream", hr)
		}
		defer stream.release()
		if hr = ffi.InitializeWithStream(init.ptr(), stream.ptr(), 0); failed(hr) {
			return hresultError("initialize the preview's stream", hr)
		}
		return nil
	}
	if init := handler.query(&iidPreviewItem); init != nil {
		defer init.release()
		var item *comObject
		hr := ffi.SHCreateItemFromParsingName(wide(path), 0, unsafe.Pointer(&iidShellItem), unsafe.Pointer(&item))
		if failed(hr) {
			return hresultError("open the preview's shell item", hr)
		}
		defer item.release()
		if hr = ffi.InitializeWithItem(init.ptr(), item.ptr(), 0); failed(hr) {
			return hresultError("initialize the preview's shell item", hr)
		}
		return nil
	}
	if init := handler.query(&iidPreviewFile); init != nil {
		defer init.release()
		if hr := ffi.InitializeWithFile(init.ptr(), wide(path), 0); failed(hr) {
			return hresultError("initialize the preview's file", hr)
		}
		return nil
	}
	return errors.New("the preview handler has no supported initializer")
}

// filePreview is the app's native preview window. Its content belongs to the registered handler; the host owns its size, file selection and life.
type filePreview struct {
	owner    *window
	hwnd     uintptr
	handler  *comObject
	frame    *previewFrame
	request  driver.QuickLookRequest
	revision uint64
}

var (
	activePreview *filePreview

	previewOnce sync.Once
	previewName *uint16
)

func previewClass() *uint16 {
	previewOnce.Do(func() {
		instance := ffi.GetModuleHandleW(0)
		name := wide("NsgoFilePreview")
		cursor := ffi.LoadCursorW(0, idcArrow)
		wc := wndClassEx{WndProc: ffi.PreviewWindowProc(previewWindowProc), Instance: instance,
			ClassName: name, Cursor: cursor}
		wc.Size = uint32(unsafe.Sizeof(wc))
		if atom, _ := ffi.RegisterClassExW(unsafe.Pointer(&wc)); atom != 0 {
			previewName = name
		}
	})
	return previewName
}

func (w *window) quickLook(request *driver.QuickLookRequest) {
	if request == nil || len(request.Paths) == 0 || !w.showsOwnWindow() {
		return
	}
	p := activePreview
	if p != nil && p.owner != w {
		p.close()
		p = nil
	}
	if p == nil {
		name := previewClass()
		if name == nil {
			return
		}
		instance := ffi.GetModuleHandleW(0)
		dpi := ffi.GetDpiForWindow(w.hwnd)
		if dpi == 0 {
			dpi = 96
		}
		const overlappedWindow, toolWindow, defaultPosition = 0x00cf0000, 0x80, 0x80000000
		hwnd, err := lastError(ffi.CreateWindowExW(toolWindow, name, nil, overlappedWindow, defaultPosition, defaultPosition, 640*dpi/96, 480*dpi/96, w.hwnd, 0, instance, 0))
		if hwnd == 0 {
			logging.Errorf("nsgo: create the file preview window: %v", err)
			return
		}
		p = &filePreview{owner: w, hwnd: hwnd}
		activePreview = p
	}
	p.request = *request
	p.request.Paths = slices.Clone(request.Paths)
	p.show(min(max(request.Index, 0), len(request.Paths)-1))
}

func (p *filePreview) show(index int) {
	if index < 0 || index >= len(p.request.Paths) {
		return
	}
	p.revision++
	revision := p.revision
	path := p.request.Paths[index]
	frame := newPreviewFrame(p.hwnd)
	handler, err := filePreviewHandler(path, frame)
	if err != nil {
		frame.hwnd.Store(0)
		previewFrameRelease(frame)
		logging.Errorf("nsgo: file preview: %v", err)
		if p.hwnd != 0 && activePreview == p && p.revision == revision {
			p.close()
		}
		return
	}
	if p.hwnd == 0 || activePreview != p || p.revision != revision {
		frame.hwnd.Store(0)
		releasePreviewHandler(handler)
		previewFrameRelease(frame)
		return
	}
	p.unload()
	if p.hwnd == 0 || activePreview != p || p.revision != revision {
		frame.hwnd.Store(0)
		releasePreviewHandler(handler)
		previewFrameRelease(frame)
		return
	}
	p.handler, p.frame = handler, frame
	// A native RPC may pump messages that close or replace the preview. Keep this call's reference until it returns and check its generation.
	handler.addRef()
	defer handler.release()
	current := func() bool { return p.hwnd != 0 && p.handler == handler && p.revision == revision }
	var area rect
	ffi.GetClientRect(p.hwnd, unsafe.Pointer(&area))
	hr := ffi.PreviewSetWindow(handler.ptr(), p.hwnd, unsafe.Pointer(&area))
	if !current() {
		return
	}
	if failed(hr) {
		logging.Errorf("nsgo: file preview: %v", hresultError("set its window", hr))
		p.close()
		return
	}
	hr = ffi.PreviewRender(handler.ptr())
	if !current() {
		return
	}
	if failed(hr) {
		logging.Errorf("nsgo: file preview: %v", hresultError("render its file", hr))
		p.close()
		return
	}
	p.request.Index = index
	ffi.SetWindowTextW(p.hwnd, wide(filepath.Base(path)))
	ffi.ShowWindow(p.hwnd, swShow)
	ffi.SetForegroundWindow(p.hwnd)
	ffi.PreviewSetFocus(handler.ptr())
}

func (p *filePreview) unload() {
	if handler := p.handler; handler != nil {
		frame := p.frame
		p.handler, p.frame = nil, nil
		frame.hwnd.Store(0)
		releasePreviewHandler(handler)
		previewFrameRelease(frame)
	}
}

func (p *filePreview) close() {
	p.revision++
	hwnd := p.hwnd
	p.hwnd = 0
	if activePreview == p {
		activePreview = nil
	}
	p.unload()
	if hwnd != 0 {
		ffi.DestroyWindow(hwnd)
	}
}

func (w *window) closeQuickLook() {
	if p := activePreview; p != nil && p.owner == w {
		p.close()
	}
}

// previewWindowProc never posts Quit: closing a preview leaves its app.
func previewWindowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	p := activePreview
	if p != nil && p.hwnd == hwnd {
		switch message {
		case wmPreviewKey:
			if p.frame != nil && p.frame.token == lParam {
				p.key(wParam)
			}
			return 0
		case wmSize:
			if p.handler != nil {
				var area rect
				ffi.GetClientRect(hwnd, unsafe.Pointer(&area))
				ffi.PreviewSetRect(p.handler.ptr(), unsafe.Pointer(&area))
			}
		case wmDestroy:
			p.revision++
			p.hwnd = 0
			activePreview = nil
			p.unload()
		}
	}
	r := ffi.DefWindowProcW(hwnd, uintptr(message), wParam, lParam)
	return r
}

// previewMessage handles the host's keys even when the handler's child has focus, then offers other keyboard messages to the native handler.
func previewMessage(m *msg) bool {
	p := activePreview
	if p == nil || m.Message < 0x100 || m.Message > 0x109 {
		return false
	}
	if m.Hwnd != p.hwnd {
		if child := ffi.IsChild(p.hwnd, m.Hwnd); child == 0 {
			return false
		}
	}
	if m.Message == wmKeyDown && p.key(m.WParam) {
		return true
	}
	if handler := p.handler; handler != nil {
		handler.addRef()
		defer handler.release()
		return ffi.PreviewTranslate(handler.ptr(), unsafe.Pointer(m)) == sOK
	}
	return false
}

func (p *filePreview) key(key uintptr) bool {
	switch key {
	case 0x1b, 0x20: // Escape, Space.
		p.close()
	case 0x25, 0x26: // Left, Up.
		p.show(p.request.Index - 1)
	case 0x27, 0x28: // Right, Down.
		p.show(p.request.Index + 1)
	default:
		return false
	}
	return true
}
