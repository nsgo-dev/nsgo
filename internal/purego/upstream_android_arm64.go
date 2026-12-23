//go:build android && arm64 && cgo

package purego

// With cgo, upstream purego supports Android, so the subset forwards to it: an
// app whose dependencies also import upstream purego then links one copy of
// purego's global assembly symbols, such as syscallX, instead of two.

import "github.com/ebitengine/purego"

const (
	RTLD_DEFAULT = purego.RTLD_DEFAULT
	RTLD_LAZY    = purego.RTLD_LAZY
	RTLD_NOW     = purego.RTLD_NOW
	RTLD_LOCAL   = purego.RTLD_LOCAL
	RTLD_GLOBAL  = purego.RTLD_GLOBAL
)

type (
	CDecl   = purego.CDecl
	Dlerror = purego.Dlerror
)

func Dlopen(path string, mode int) (uintptr, error) { return purego.Dlopen(path, mode) }

func Dlsym(handle uintptr, name string) (uintptr, error) { return purego.Dlsym(handle, name) }

func Dlclose(handle uintptr) error { return purego.Dlclose(handle) }

func RegisterLibFunc(fptr any, handle uintptr, name string) {
	purego.RegisterLibFunc(fptr, handle, name)
}

func RegisterFunc(fptr any, cfn uintptr) { purego.RegisterFunc(fptr, cfn) }

func SyscallN(fn uintptr, args ...uintptr) (r1, r2, err uintptr) {
	return purego.SyscallN(fn, args...)
}

func NewCallback(fn any) uintptr { return purego.NewCallback(fn) }
