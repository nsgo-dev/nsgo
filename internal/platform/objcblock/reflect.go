//go:build darwin

package objcblock

import (
	"fmt"
	"reflect"
	"strings"
	"structs"
	"unsafe"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// NewReflected is NewWithCleanup for an app's block through the public
// apple.NewBlock, whose signature NSGo cannot know: one adapters.go takes
// runs as New's does, and any other with reflection at each call. NSGo's
// own blocks and methods never come here (TestObjectiveCBlocksUseTheBridge).
func NewReflected(fn any, cleanup func()) objc.Block {
	if !isFunc(fn) {
		panic("objcblock: expected a non-nil function")
	}
	kind, signature, hook, ok := adapt(fn, 0)
	if !ok {
		var err error
		if kind, signature, hook, err = reflectAdapt(fn); err != nil {
			panic(fmt.Sprintf("objcblock: %v", err))
		}
	}
	return ffi.NewBlock(kind, signature, hook, cleanup)
}

// reflectAdapt adapts a block of a signature adapters.go lacks with
// reflection at each call: what adapters.go does for NSGo's own
// signatures without it.
func reflectAdapt(fn any) (ffi.Kind, string, ffi.Hook, error) {
	v := reflect.ValueOf(fn)
	t := v.Type()
	if t.NumOut() > 1 {
		return 0, "", nil, fmt.Errorf("%s returns more than one value", t)
	}
	if t.NumIn() == 0 || t.In(0) != reflect.TypeFor[objc.Block]() {
		return 0, "", nil, fmt.Errorf("%s does not take objc.Block first", t)
	}
	var enc strings.Builder
	kind, readResult := ffi.KindWord, func([]reflect.Value) ffi.Result { return ffi.Result{} }
	if t.NumOut() == 1 {
		k, ok := resultKind(t.Out(0))
		if !ok {
			return 0, "", nil, fmt.Errorf("%s returns a %s", t, t.Out(0))
		}
		kind = k
		readResult = func(out []reflect.Value) ffi.Result { return result(out[0]) }
		e, err := encode(t.Out(0))
		if err != nil {
			return 0, "", nil, err
		}
		enc.WriteString(e)
	} else {
		enc.WriteString("v")
	}
	enc.WriteString("@?")
	for i := 1; i < t.NumIn(); i++ {
		if !readable(t.In(i)) {
			return 0, "", nil, fmt.Errorf("%s takes a %s", t, t.In(i))
		}
		e, err := encode(t.In(i))
		if err != nil {
			return 0, "", nil, err
		}
		enc.WriteString(e)
	}
	hook := func(a ffi.Args) ffi.Result {
		in := make([]reflect.Value, t.NumIn())
		in[0] = reflect.ValueOf(objc.Block(a.Block()))
		for i := 1; i < len(in); i++ {
			in[i] = read(&a, t.In(i))
		}
		return readResult(v.Call(in))
	}
	return kind, enc.String(), hook, nil
}

var hostLayout = reflect.TypeFor[structs.HostLayout]()

// fields lists the scalar kinds of t's fields, flattened.
func fields(t reflect.Type) []reflect.Kind {
	switch t.Kind() {
	case reflect.Struct:
		var out []reflect.Kind
		for field := range t.Fields() {
			if field.Type != hostLayout {
				out = append(out, fields(field.Type)...)
			}
		}
		return out
	case reflect.Array:
		var out []reflect.Kind
		for range t.Len() {
			out = append(out, fields(t.Elem())...)
		}
		return out
	}
	return []reflect.Kind{t.Kind()}
}

// doubles returns how many doubles t is made of, or 0 when it is not all
// doubles.
func doubles(t reflect.Type) int {
	fs := fields(t)
	for _, k := range fs {
		if k != reflect.Float64 {
			return 0
		}
	}
	return len(fs)
}

func hasFloats(t reflect.Type) bool {
	for _, k := range fields(t) {
		if k == reflect.Float32 || k == reflect.Float64 {
			return true
		}
	}
	return false
}

func readable(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.Pointer, reflect.UnsafePointer:
		return true
	case reflect.Struct:
		n := doubles(t)
		return n > 0 && n <= 4 || !hasFloats(t) || t.Size() > 16
	}
	return false
}

func read(a *ffi.Args, t reflect.Type) reflect.Value {
	v := reflect.New(t).Elem()
	switch t.Kind() {
	case reflect.Bool:
		v.SetBool(a.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		w := a.Word()
		switch t.Size() {
		case 1:
			v.SetInt(int64(int8(w)))
		case 2:
			v.SetInt(int64(int16(w)))
		case 4:
			v.SetInt(int64(int32(w)))
		default:
			v.SetInt(int64(w))
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		v.SetUint(uint64(a.Word()))
	case reflect.Float32:
		v.SetFloat(float64(a.Float32()))
	case reflect.Float64:
		v.SetFloat(a.Float64())
	case reflect.Pointer, reflect.UnsafePointer:
		p := a.Ptr()
		*(*unsafe.Pointer)(v.Addr().UnsafePointer()) = p
	case reflect.Struct:
		p := v.Addr().UnsafePointer()
		switch n := doubles(t); {
		case n > 0 && n <= 4:
			a.Doubles(p, n)
		case t.Size() <= 16:
			a.Pair(p, t.Size())
		default:
			a.Memory(p, t.Size())
		}
	}
	return v
}

func resultKind(t reflect.Type) (ffi.Kind, bool) {
	switch t.Kind() {
	case reflect.Float32, reflect.Float64:
		return ffi.KindFloats, true
	case reflect.Struct:
		switch n := doubles(t); {
		case n == 4:
			return ffi.KindRect, true
		case n > 0 && n <= 2:
			return ffi.KindFloats, true
		case !hasFloats(t) && t.Size() <= 16:
			return ffi.KindPair, true
		case t.Size() == 48 && n == 0:
			return ffi.KindMemory6, true
		}
		return 0, false
	}
	return ffi.KindWord, readable(t)
}

func result(v reflect.Value) ffi.Result {
	switch v.Kind() {
	case reflect.Bool:
		return ffi.ResultBool(v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return ffi.ResultWord(uintptr(v.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return ffi.ResultWord(uintptr(v.Uint()))
	case reflect.Float32:
		return ffi.ResultFloat32(float32(v.Float()))
	case reflect.Float64:
		return ffi.ResultFloat64(v.Float())
	case reflect.Pointer, reflect.UnsafePointer:
		return ffi.ResultWord(uintptr(v.UnsafePointer()))
	}
	p := reflect.New(v.Type())
	p.Elem().Set(v)
	return ffi.ResultOf(p.UnsafePointer(), v.Type().Size())
}

// encode returns t's Objective-C type encoding, as the Objective-C
// runtime encodes a method's.
func encode(t reflect.Type) (string, error) {
	switch t {
	case reflect.TypeFor[objc.ID]():
		return "@", nil
	case reflect.TypeFor[objc.Block]():
		return "@?", nil
	case reflect.TypeFor[objc.SEL]():
		return ":", nil
	case reflect.TypeFor[objc.Class]():
		return "#", nil
	}
	switch t.Kind() {
	case reflect.Bool:
		return "B", nil
	case reflect.Int8:
		return "c", nil
	case reflect.Uint8:
		return "C", nil
	case reflect.Int16:
		return "s", nil
	case reflect.Uint16:
		return "S", nil
	case reflect.Int32:
		return "i", nil
	case reflect.Uint32:
		return "I", nil
	case reflect.Int, reflect.Int64:
		return "q", nil
	case reflect.Uint, reflect.Uint64, reflect.Uintptr:
		return "Q", nil
	case reflect.Float32:
		return "f", nil
	case reflect.Float64:
		return "d", nil
	case reflect.UnsafePointer:
		return "^v", nil
	case reflect.Pointer:
		e, err := encode(t.Elem())
		return "^" + e, err
	case reflect.Struct:
		var b strings.Builder
		b.WriteString("{" + t.Name() + "=")
		for field := range t.Fields() {
			if field.Type == hostLayout {
				continue
			}
			e, err := encode(field.Type)
			if err != nil {
				return "", err
			}
			b.WriteString(e)
		}
		b.WriteByte('}')
		return b.String(), nil
	}
	return "", fmt.Errorf("unsupported callback type %s", t)
}
