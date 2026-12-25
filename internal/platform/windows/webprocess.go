//go:build windows

package windows

import (
	"syscall"
	"unsafe"
)

var iidEnvironment8 = parseGUID("d6eb91dd-c3d2-45e5-bd29-6dc2bc4de9cf")

const (
	env8GetProcessInfos     = 18 // ICoreWebView2Environment8
	processInfosGetCount    = 3  // ICoreWebView2ProcessInfoCollection
	processInfosGetValueAt  = 4
	processInfoGetProcessID = 3 // ICoreWebView2ProcessInfo
	processInfoGetKind      = 4
	processKindRenderer     = 1 // COREWEBVIEW2_PROCESS_KIND
)

// webRendererPIDs lists the renderer processes of env's browser, which the test surface's EndWebProcess ends.
func webRendererPIDs(env *comObject) []uint32 {
	if env == nil {
		return nil
	}
	env8 := env.query(&iidEnvironment8)
	if env8 == nil {
		return nil
	}
	defer env8.release()
	var infos *comObject
	if failed(env8.call(env8GetProcessInfos, uintptr(unsafe.Pointer(&infos)))) || infos == nil {
		return nil
	}
	defer infos.release()
	var count uint32
	infos.call(processInfosGetCount, uintptr(unsafe.Pointer(&count)))
	var pids []uint32
	for i := range count {
		var info *comObject
		if failed(infos.call(processInfosGetValueAt, uintptr(i), uintptr(unsafe.Pointer(&info)))) || info == nil {
			continue
		}
		var pid, kind int32
		info.call(processInfoGetProcessID, uintptr(unsafe.Pointer(&pid)))
		info.call(processInfoGetKind, uintptr(unsafe.Pointer(&kind)))
		info.release()
		if kind == processKindRenderer && pid > 0 {
			pids = append(pids, uint32(pid))
		}
	}
	return pids
}

// terminatePID ends the process pid.
func terminatePID(pid uint32) error {
	const processTerminate = 0x0001
	h, err := syscall.OpenProcess(processTerminate, false, pid)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(h)
	return syscall.TerminateProcess(h, 1)
}
