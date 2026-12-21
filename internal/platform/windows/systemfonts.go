//go:build windows

package windows

import (
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

func init() { driver.SystemFontLister = SystemFonts }

var iidDWriteFont1 = parseGUID("acd16696-8c14-4f5d-877e-fe3fc1d32738")

// SystemFonts enumerates installed font families via DirectWrite.
func SystemFonts() []driver.SystemFontFamily {
	c := systemFonts()
	if c == nil {
		return nil
	}
	defer c.release()

	count := uint32(ffi.CollectionGetFontFamilyCount(c.ptr()))
	if count == 0 {
		return nil
	}
	enUS := wide("en-us")
	out := make([]driver.SystemFontFamily, 0, count)
	for i := range count {
		var family *comObject
		if failed(ffi.CollectionGetFontFamily(c.ptr(), uintptr(i), unsafe.Pointer(&family))) || family == nil {
			continue
		}
		var names *comObject
		var name string
		if !failed(ffi.FamilyGetFamilyNames(family.ptr(), unsafe.Pointer(&names))) && names != nil {
			name = readLocalizedFontName(names, enUS)
			names.release()
		}
		if name == "" {
			family.release()
			continue
		}
		var mono bool
		var font *comObject
		if !failed(ffi.FamilyGetFirstMatchingFont(family.ptr(), fontWeight(driver.FontWeightNormal), dwStretchNormal, dwStyleNormal, unsafe.Pointer(&font))) && font != nil {
			if f1 := font.query(&iidDWriteFont1); f1 != nil {
				mono = int32(ffi.Font1IsMonospacedFont(f1.ptr())) != 0
				f1.release()
			}
			font.release()
		}
		family.release()
		out = append(out, driver.SystemFontFamily{
			Name:      name,
			Monospace: mono,
		})
	}
	return driver.NormalizeSystemFonts(out)
}

func readLocalizedFontName(names *comObject, enUS *uint16) string {
	var idx uint32
	var exists int32
	if failed(ffi.LocalizedStringsFindLocaleName(names.ptr(), enUS, &idx, &exists)) || exists == 0 {
		if uint32(ffi.LocalizedStringsGetCount(names.ptr())) == 0 {
			return ""
		}
		idx = 0
	}
	var length uint32
	if failed(ffi.LocalizedStringsGetStringLength(names.ptr(), uintptr(idx), &length)) || length == 0 {
		return ""
	}
	buf := make([]uint16, length+1)
	if failed(ffi.LocalizedStringsGetString(names.ptr(), uintptr(idx), &buf[0], uintptr(len(buf)))) {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
