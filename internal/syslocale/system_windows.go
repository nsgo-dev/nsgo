package syslocale

import (
	"strings"
	"syscall"
	"unsafe"
)

// localeNameMaxLength is LOCALE_NAME_MAX_LENGTH, in UTF-16 units with the terminating NUL.
const localeNameMaxLength = 85

var getUserDefaultLocaleName = syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultLocaleName")

// System returns the user's locale as a BCP 47 tag, such as "en-US".
func System() string {
	var buf [localeNameMaxLength]uint16
	if n, _, _ := getUserDefaultLocaleName.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))); n == 0 {
		return ""
	}
	// An alternate sort order follows an underscore, as in "de-DE_phoneb".
	name, _, _ := strings.Cut(syscall.UTF16ToString(buf[:]), "_")
	return name
}
