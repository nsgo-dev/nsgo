//go:build windows

package windows

import (
	"sync"
	"sync/atomic"
	"unsafe"
)

type renderingParamsKey struct {
	monitor   uintptr
	symmetric bool
}

var (
	renderingParamsMu    sync.Mutex
	renderingParamsCache = map[renderingParamsKey]*comObject{}
	renderingParamsGen   atomic.Uint64
)

func init() {
	renderingParamsGen.Store(1)
}

func renderingParamsGeneration() uint64 {
	return renderingParamsGen.Load()
}

// invalidateRenderingParams releases cached IDWriteRenderingParams objects and
// advances the generation counter so cached canvas recordings re-record with
// the new display or font-smoothing settings.
func invalidateRenderingParams() {
	renderingParamsMu.Lock()
	for k, p := range renderingParamsCache {
		p.release()
		delete(renderingParamsCache, k)
	}
	renderingParamsMu.Unlock()
	renderingParamsGen.Add(1)
}

func fontSmoothingEnabled() bool {
	var enabled int32 = 1
	r, _, _ := systemParametersInfoW.Call(spiGetFontSmoothing, 0, uintptr(unsafe.Pointer(&enabled)), 0)
	return r == 0 || enabled != 0
}

// renderingParamsFor returns an AddRef'd IDWriteRenderingParams for the monitor
// displaying hwnd (or the default monitor when hwnd == 0) at scale pixels per
// point. Callers must release the returned COM object.
func renderingParamsFor(hwnd uintptr, scale float32) *comObject {
	var monitor uintptr
	if hwnd != 0 {
		monitor, _, _ = monitorFromWindow.Call(hwnd, monitorDefaultNear)
	}
	symmetric := useSymmetricTextRendering(scale)
	key := renderingParamsKey{monitor: monitor, symmetric: symmetric}

	renderingParamsMu.Lock()
	if cached := renderingParamsCache[key]; cached != nil {
		cached.addRef()
		renderingParamsMu.Unlock()
		return cached
	}
	renderingParamsMu.Unlock()

	params := buildRenderingParams(monitor, symmetric)
	if params == nil {
		return nil
	}

	renderingParamsMu.Lock()
	if existing := renderingParamsCache[key]; existing != nil {
		existing.addRef()
		renderingParamsMu.Unlock()
		params.release()
		return existing
	}
	params.addRef()
	renderingParamsCache[key] = params
	renderingParamsMu.Unlock()
	return params
}

// setTextRenderingParams configures dc's DirectWrite text rendering params for
// hwnd and scale.
func setTextRenderingParams(dc *comObject, hwnd uintptr, scale float32) {
	if dc == nil {
		return
	}
	if p := renderingParamsFor(hwnd, scale); p != nil {
		dc.call(rtSetTextRenderingParams, p.ptr())
		p.release()
	}
}

func buildRenderingParams(monitor uintptr, symmetric bool) *comObject {
	factory := dwriteFactory()
	if factory == nil {
		return nil
	}
	var base *comObject
	if monitor != 0 {
		factory.call(dwCreateMonitorRenderingParams, monitor, uintptr(unsafe.Pointer(&base)))
	}
	if base == nil {
		if failed(factory.call(dwCreateRenderingParams, uintptr(unsafe.Pointer(&base)))) || base == nil {
			return nil
		}
	}
	defer base.release()

	baseGamma := base.getFloat(rpGetGamma)
	baseContrast := base.getFloat(rpGetEnhancedContrast)
	baseGrayscale := baseContrast
	if p1 := base.query(&iidDWriteRenderingParams1); p1 != nil {
		baseGrayscale = p1.getFloat(rp1GetGrayscaleEnhancedContrast)
		p1.release()
	}
	baseMode := uint32(base.call(rpGetRenderingMode))
	baseGridFit := dwGridFitModeDefault
	if p2 := base.query(&iidDWriteRenderingParams2); p2 != nil {
		baseGridFit = uint32(p2.call(rp2GetGridFitMode))
		p2.release()
	}

	spec := resolveRenderingParams(baseGamma, baseContrast, baseGrayscale, baseMode, baseGridFit, fontSmoothingEnabled(), symmetric)

	if f2 := factory.query(&iidDWriteFactory2); f2 != nil {
		var custom *comObject
		hr := f2.callF(dw2CreateCustomRenderingParams, 0b1111,
			f32(spec.gamma), f32(spec.enhancedContrast), f32(spec.grayscaleEnhancedContrast), f32(spec.clearTypeLevel),
			uintptr(spec.pixelGeometry), uintptr(spec.renderingMode), uintptr(spec.gridFitMode),
			uintptr(unsafe.Pointer(&custom)))
		f2.release()
		if !failed(hr) && custom != nil {
			return custom
		}
	}
	if f1 := factory.query(&iidDWriteFactory1); f1 != nil {
		var custom *comObject
		hr := f1.callF(dw1CreateCustomRenderingParams, 0b1111,
			f32(spec.gamma), f32(spec.enhancedContrast), f32(spec.grayscaleEnhancedContrast), f32(spec.clearTypeLevel),
			uintptr(spec.pixelGeometry), uintptr(spec.renderingMode),
			uintptr(unsafe.Pointer(&custom)))
		f1.release()
		if !failed(hr) && custom != nil {
			return custom
		}
	}
	var custom *comObject
	if failed(factory.callF(dwCreateCustomRenderingParams, 0b111,
		f32(spec.gamma), f32(spec.enhancedContrast), f32(spec.clearTypeLevel),
		uintptr(spec.pixelGeometry), uintptr(spec.renderingMode),
		uintptr(unsafe.Pointer(&custom)))) || custom == nil {
		return nil
	}
	return custom
}
