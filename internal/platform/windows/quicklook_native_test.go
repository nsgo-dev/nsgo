//go:build windows

package windows

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

func TestRegisteredTextPreviewHandler(t *testing.T) {
	if testing.Short() {
		t.Skip("uses the system's registered file preview handler")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr := ffi.CoInitializeEx(0, 2); failed(hr) {
		t.Fatal(hresultError("initialize COM", hr))
	}
	defer ffi.CoUninitialize()
	file := filepath.Join(t.TempDir(), "NSGo preview 1372.txt")
	if err := os.WriteFile(file, []byte("NSGo native file preview 1372"), 0600); err != nil {
		t.Fatal(err)
	}
	frame := newPreviewFrame(0)
	defer previewFrameRelease(frame)
	handler, err := filePreviewHandler(file, frame)
	if err != nil {
		t.Fatal(err)
	}
	defer releasePreviewHandler(handler)
	instance := ffi.GetModuleHandleW(0)
	hwnd, err := lastError(ffi.CreateWindowExW(0, wide("STATIC"), wide("NSGo preview 1372"), 0x00cf0000, 0, 0, 640, 480, 0, 0, instance, 0))
	if hwnd == 0 {
		t.Fatalf("create the preview's window: %v", err)
	}
	defer ffi.DestroyWindow(hwnd)
	defer ffi.PreviewUnload(handler.ptr())
	frame.hwnd.Store(hwnd)
	area := rect{Right: 640, Bottom: 480}
	if hr := ffi.PreviewSetWindow(handler.ptr(), hwnd, unsafe.Pointer(&area)); failed(hr) {
		t.Fatal(hresultError("set the preview's window", hr))
	}
	if hr := ffi.PreviewRender(handler.ptr()); failed(hr) {
		t.Fatal(hresultError("render the preview", hr))
	}
	if hr := ffi.PreviewSetRect(handler.ptr(), unsafe.Pointer(&rect{Right: 320, Bottom: 240})); failed(hr) {
		t.Fatal(hresultError("resize the preview", hr))
	}
	if hr := ffi.PreviewUnload(handler.ptr()); failed(hr) {
		t.Fatal(hresultError("unload the preview", hr))
	}
}

// TestPreviewFrameCOM checks the actual Win32 table ABI and invokes the site's vtable, as a native handler does across COM's process boundary.
func TestPreviewFrameCOM(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	frame := newPreviewFrame(0)
	object := (*comObject)(unsafe.Pointer(frame))
	defer previewFrameRelease(frame)
	queried := object.query(&iidPreviewFrame)
	if queried == nil || queried != object {
		t.Fatal("the site does not expose IPreviewHandlerFrame")
	}
	queried.release()
	if unknown := object.query(&iidPreviewItem); unknown != nil {
		unknown.release()
		t.Fatal("the site exposed an unrelated interface")
	}
	runtime.GC()
	if _, ok := previewFrames.Load(frame.ptr()); !ok {
		t.Fatal("a live native site was unpinned")
	}
	var info previewFrameInfo
	if hr := object.call(3, uintptr(unsafe.Pointer(&info))); failed(hr) {
		t.Fatal(hresultError("read the native accelerator table", hr))
	}
	defer ffi.DestroyAcceleratorTable(info.Accelerators)
	var table [6]previewAccelerator
	n := ffi.CopyAcceleratorTableW(info.Accelerators, unsafe.Pointer(&table[0]), uintptr(len(table)))
	if n != 6 || info.Count != 6 {
		t.Fatalf("native accelerator counts = %d, %d", n, info.Count)
	}
	for i, key := range []uint16{0x1b, 0x20, 0x25, 0x26, 0x27, 0x28} {
		if table[i].Key != key || table[i].Flags&1 == 0 {
			t.Fatalf("native accelerator %d = %+v", i, table[i])
		}
	}
	if hr := object.call(4, uintptr(unsafe.Pointer(&msg{Message: wmKeyDown, WParam: 0x1b}))); hr != 1 {
		t.Fatalf("detached site's accelerator result = %#x", hr)
	}
}

// TestNativePreviewSelectionAndClose uses the registered text previewer, including its separate-process keyboard forwarding through our COM site.
func TestNativePreviewSelectionAndClose(t *testing.T) {
	if testing.Short() {
		t.Skip("uses the system's registered file preview handler")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr := ffi.CoInitializeEx(0, 2); failed(hr) {
		t.Fatal(hresultError("initialize COM", hr))
	}
	defer ffi.CoUninitialize()
	paths := []string{filepath.Join(t.TempDir(), "first #日本.txt"), filepath.Join(t.TempDir(), "second.txt")}
	for _, path := range paths {
		if err := os.WriteFile(path, []byte(filepath.Base(path)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	instance := ffi.GetModuleHandleW(0)
	hwnd, err := lastError(ffi.CreateWindowExW(0, wide("STATIC"), nil, 0x00cf0000, 0, 0, 240, 120, 0, 0, instance, 0))
	if hwnd == 0 {
		t.Fatalf("create the owner window: %v", err)
	}
	defer ffi.DestroyWindow(hwnd)
	w := &window{hwnd: hwnd}
	defer w.closeQuickLook()
	w.quickLook(&driver.QuickLookRequest{Paths: paths})
	p := activePreview
	if p == nil || p.handler == nil {
		t.Fatal("the registered handler did not render the first file")
	}
	pump := func(until func() bool) {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Second); !until(); time.Sleep(time.Millisecond) {
			var m msg
			for {
				ok := ffi.PeekMessageW(unsafe.Pointer(&m), 0, 0, 0, 1)
				if ok == 0 {
					break
				}
				if !previewMessage(&m) {
					ffi.TranslateMessage(unsafe.Pointer(&m))
					ffi.DispatchMessageW(unsafe.Pointer(&m))
				}
			}
			if time.Now().After(deadline) {
				t.Fatal("the native handler did not forward the preview key")
			}
		}
	}
	focus := func() uintptr {
		t.Helper()
		var hwnd uintptr
		if hr := p.handler.call(8, uintptr(unsafe.Pointer(&hwnd))); failed(hr) || hwnd == 0 {
			t.Fatal(hresultError("find the native preview's focused control", hr))
		}
		return hwnd
	}
	text := func(index int) {
		t.Helper()
		var buf [1024]uint16
		var count uintptr
		// WM_GETTEXT is marshalled by Windows to the handler's native edit control, so this reads the rendered file, not our request.
		ok, err := lastError(ffi.SendMessageTimeoutW(focus(), 0x0d, uintptr(len(buf)), &buf[0], 2, 2000, &count))
		if ok == 0 {
			t.Fatalf("read the native preview text: %v", err)
		}
		got := syscall.UTF16ToString(buf[:])
		if want := filepath.Base(paths[index]); !strings.Contains(got, want) {
			t.Fatalf("native preview text = %q, want %q", got, want)
		}
		t.Logf("native preview text: %q", got)
	}
	send := func(key uintptr) {
		t.Helper()
		if ok, err := lastError(ffi.PostMessageW(focus(), wmKeyDown, key, 1)); ok == 0 {
			t.Fatalf("send the native preview key: %v", err)
		}
	}
	text(0)
	send(0x27)
	pump(func() bool { return p.request.Index == 1 || p.hwnd == 0 })
	if p.hwnd == 0 || p.handler == nil {
		t.Fatal("switching the file closed the panel")
	}
	text(1)
	w.quickLook(&driver.QuickLookRequest{Paths: paths})
	if p.request.Index != 0 || p.handler == nil {
		t.Fatal("an app update did not replace the preview file")
	}
	text(0)
	send(0x1b)
	pump(func() bool { return p.hwnd == 0 })
	if activePreview != nil || p.handler != nil || p.frame != nil {
		t.Fatal("closing the panel retained its native handler")
	}
	w.quickLook(&driver.QuickLookRequest{Paths: paths, Index: 1})
	p = activePreview
	if p == nil || p.handler == nil {
		t.Fatal("reopening the native preview failed")
	}
	text(1)
	w.closeQuickLook()
	if activePreview != nil || p.hwnd != 0 || p.handler != nil || p.frame != nil {
		t.Fatal("owner cleanup retained the preview window or its handler")
	}
}
