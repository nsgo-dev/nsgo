//go:build windows

package windows

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// The vtables of the elements' interfaces, IUnknown's three methods
// first. ElementProviderFromPoint and RangeValue's SetValue take doubles,
// which callbacks receive only as words: their slots hold thunks that
// move them (uiaFromPointThunk, uiaSetRangeThunk in uia_*.s).
var uiaSimpleVtbl, uiaFragmentVtbl, uiaRootVtbl, uiaInvokeVtbl, uiaToggleVtbl, uiaRangeVtbl,
	uiaExpandVtbl, uiaSelectionVtbl, uiaSelectionProviderVtbl, uiaValueVtbl [16]uintptr

func init() {
	uiaQI := ffi.UIAQueryInterface(func(a0 unsafe.Pointer, a1 unsafe.Pointer, a2 *unsafe.Pointer) uintptr {
		return uiaQueryInterface((*uiaIface)(a0), (*guid)(a1), a2)
	})
	uiaAR := ffi.UIAAddRef(func(a0 unsafe.Pointer) uintptr { return uiaAddRef((*uiaIface)(a0)) })
	uiaRel := ffi.UIARelease(func(a0 unsafe.Pointer) uintptr { return uiaRelease((*uiaIface)(a0)) })

	uiaSimpleVtbl = [16]uintptr{uiaQI, uiaAR, uiaRel,
		ffi.UIAProviderOptions(func(a0 unsafe.Pointer, a1 *int32) uintptr { return uiaProviderOptions((*uiaIface)(a0), a1) }),
		ffi.UIAGetPatternProvider(func(a0 unsafe.Pointer, a1 uintptr, a2 *unsafe.Pointer) uintptr {
			return uiaGetPatternProvider((*uiaIface)(a0), a1, a2)
		}),
		ffi.UIAGetPropertyValue(func(a0 unsafe.Pointer, a1 uintptr, a2 unsafe.Pointer) uintptr {
			return uiaGetPropertyValue((*uiaIface)(a0), a1, (*variant)(a2))
		}),
		ffi.UIAHostProvider(func(a0 unsafe.Pointer, a1 *uintptr) uintptr { return uiaHostProvider((*uiaIface)(a0), a1) }),
	}
	uiaFragmentVtbl = [16]uintptr{uiaQI, uiaAR, uiaRel,
		ffi.UIANavigate(func(a0 unsafe.Pointer, a1 uintptr, a2 *unsafe.Pointer) uintptr {
			return uiaNavigate((*uiaIface)(a0), a1, a2)
		}),
		ffi.UIARuntimeID(func(a0 unsafe.Pointer, a1 *uintptr) uintptr { return uiaRuntimeID((*uiaIface)(a0), a1) }),
		ffi.UIABoundingRectangle(func(a0 unsafe.Pointer, a1 unsafe.Pointer) uintptr {
			return uiaBoundingRectangle((*uiaIface)(a0), (*uiaRect)(a1))
		}),
		ffi.UIAEmbeddedRoots(func(a0 unsafe.Pointer, a1 *uintptr) uintptr { return uiaEmbeddedRoots((*uiaIface)(a0), a1) }),
		ffi.UIASetFocus(func(a0 unsafe.Pointer) uintptr { return uiaSetFocus((*uiaIface)(a0)) }),
		ffi.UIAFragmentRoot(func(a0 unsafe.Pointer, a1 *unsafe.Pointer) uintptr { return uiaFragmentRoot((*uiaIface)(a0), a1) }),
	}
	uiaRootVtbl = [16]uintptr{uiaQI, uiaAR, uiaRel,
		ffi.UIAElementProviderFromPoint(func(i unsafe.Pointer, x, y float64, out *unsafe.Pointer) uintptr {
			return uiaElementFromPoint((*uiaIface)(i), x, y, out)
		}),
		ffi.UIAGetFocus(func(a0 unsafe.Pointer, a1 *unsafe.Pointer) uintptr { return uiaGetFocus((*uiaIface)(a0), a1) }),
	}
	uiaInvokeVtbl = [16]uintptr{uiaQI, uiaAR, uiaRel,
		ffi.UIAInvoke(func(a0 unsafe.Pointer) uintptr { return uiaInvoke((*uiaIface)(a0)) }),
	}
	uiaToggleVtbl = [16]uintptr{uiaQI, uiaAR, uiaRel,
		ffi.UIAInvoke(func(a0 unsafe.Pointer) uintptr { return uiaInvoke((*uiaIface)(a0)) }),
		ffi.UIAToggleState(func(a0 unsafe.Pointer, a1 *int32) uintptr { return uiaToggleState((*uiaIface)(a0), a1) }),
	}
	uiaRangeVtbl = [16]uintptr{uiaQI, uiaAR, uiaRel,
		ffi.UIASetRangeValue(func(i unsafe.Pointer, value float64) uintptr { return (*uiaIface)(i).el.setRange(value) }),
		ffi.UIARangeValue(func(a0 unsafe.Pointer, a1 *float64) uintptr { return uiaRangeValue((*uiaIface)(a0), a1) }),
		ffi.UIAReadOnly(func(a0 unsafe.Pointer, a1 *int32) uintptr { return uiaReadOnly((*uiaIface)(a0), a1) }),
		ffi.UIARangeMax(func(a0 unsafe.Pointer, a1 *float64) uintptr { return uiaRangeMax((*uiaIface)(a0), a1) }),
		ffi.UIARangeMin(func(a0 unsafe.Pointer, a1 *float64) uintptr { return uiaRangeMin((*uiaIface)(a0), a1) }),
		ffi.UIARangeStep(func(a0 unsafe.Pointer, a1 *float64) uintptr { return uiaRangeStep((*uiaIface)(a0), a1) }),
		ffi.UIARangeStep(func(a0 unsafe.Pointer, a1 *float64) uintptr { return uiaRangeStep((*uiaIface)(a0), a1) }),
	}
	uiaExpandVtbl = [16]uintptr{uiaQI, uiaAR, uiaRel,
		ffi.UIAExpand(func(a0 unsafe.Pointer) uintptr { return uiaExpand((*uiaIface)(a0)) }),
		ffi.UIACollapse(func(a0 unsafe.Pointer) uintptr { return uiaCollapse((*uiaIface)(a0)) }),
		ffi.UIAExpandState(func(a0 unsafe.Pointer, a1 *int32) uintptr { return uiaExpandState((*uiaIface)(a0), a1) }),
	}
	uiaSelectionVtbl = [16]uintptr{uiaQI, uiaAR, uiaRel,
		ffi.UIASelect(func(a0 unsafe.Pointer) uintptr { return uiaSelect((*uiaIface)(a0)) }),
		ffi.UIASelect(func(a0 unsafe.Pointer) uintptr { return uiaSelect((*uiaIface)(a0)) }),
		ffi.UIANotImplemented(func(a0 unsafe.Pointer) uintptr { return uiaNotImplemented((*uiaIface)(a0)) }),
		ffi.UIAIsSelected(func(a0 unsafe.Pointer, a1 *int32) uintptr { return uiaIsSelected((*uiaIface)(a0), a1) }),
		ffi.UIASelectionContainer(func(a0 unsafe.Pointer, a1 *unsafe.Pointer) uintptr { return uiaSelectionContainer((*uiaIface)(a0), a1) }),
	}
	uiaSelectionProviderVtbl = [16]uintptr{uiaQI, uiaAR, uiaRel,
		ffi.UIAGetSelection(func(a0 unsafe.Pointer, a1 *uintptr) uintptr { return uiaGetSelection((*uiaIface)(a0), a1) }),
		ffi.UIACanSelectMultiple(func(a0 unsafe.Pointer, a1 *int32) uintptr { return uiaCanSelectMultiple((*uiaIface)(a0), a1) }),
		ffi.UIASelectionRequired(func(a0 unsafe.Pointer, a1 *int32) uintptr { return uiaSelectionRequired((*uiaIface)(a0), a1) }),
	}
	uiaValueVtbl = [16]uintptr{uiaQI, uiaAR, uiaRel,
		ffi.UIASetFieldValue(func(a0 unsafe.Pointer, a1 *uint16) uintptr { return uiaSetFieldValue((*uiaIface)(a0), a1) }),
		ffi.UIAFieldValue(func(a0 unsafe.Pointer, a1 *uintptr) uintptr { return uiaFieldValue((*uiaIface)(a0), a1) }),
		ffi.UIAReadOnly(func(a0 unsafe.Pointer, a1 *int32) uintptr { return uiaReadOnly((*uiaIface)(a0), a1) }),
	}
}

// variantArg is a whole VARIANT, 24 bytes on amd64 and arm64: variant and
// the rest of its union, which the callee may copy.
type variantArg struct {
	v variant
	_ uint64
}

// raisePropertyChanged calls UiaRaiseAutomationPropertyChangedEvent with
// copies of was and now, which it takes by value.
func raisePropertyChanged(provider uintptr, property int32, was, now *variant) {
	a, b := variantArg{v: *was}, variantArg{v: *now}
	ffi.UiaRaiseAutomationPropertyChangedEvent(provider, property, unsafe.Pointer(&a), unsafe.Pointer(&b))
}
