package core

import "github.com/nsgo-dev/nsgo/internal/driver"

// unwrapPlatform unwraps platform wrappers (such as engine's observed) without the wrapper referencing any optional feature enabler interface.
func unwrapPlatform(te driver.TextEngine) any {
	var p any = te
	for {
		u, ok := p.(driver.PlatformUnwrapper)
		if !ok {
			return p
		}
		p = u.UnwrapPlatform()
	}
}

func (t *Tree) enableShaders() {
	if p, ok := unwrapPlatform(t.text).(driver.ShaderEnabler); ok {
		p.EnableShaders()
	}
}

func (t *Tree) enableCanvas() {
	if p, ok := unwrapPlatform(t.text).(driver.CanvasEnabler); ok {
		p.EnableCanvas()
	}
}

func (t *Tree) enableCanvasShaders() {
	if p, ok := unwrapPlatform(t.text).(driver.CanvasShaderEnabler); ok {
		p.EnableCanvasShaders()
	}
}

func (t *Tree) enableVideo() {
	if p, ok := unwrapPlatform(t.text).(driver.VideoEnabler); ok {
		p.EnableVideo()
	}
}

func (t *Tree) enableWebView() {
	if p, ok := unwrapPlatform(t.text).(driver.WebViewEnabler); ok {
		p.EnableWebView()
	}
}

func (t *Tree) enableNative() {
	if p, ok := unwrapPlatform(t.text).(driver.NativeEnabler); ok {
		p.EnableNative()
	}
}

// enableGPU links the backend's GPU views and connects t's frames to its surface.
func (t *Tree) enableGPU() {
	if e, ok := unwrapPlatform(t.text).(driver.GPUEnabler); ok {
		e.EnableGPU()
	}
	// SetPlatform reconnects through this hook, so an app with no GPU view links no submitter.
	t.reconnectGPU = t.connectGPU
	t.connectGPU()
}

// connectGPU sends t's GPU frames to the surface t mounts on, once the engine names it (SetPlatform), or else to the text engine's: a window's frames must reach its own surface, which holds its views' layers, not the first window's (#2760). A submitter set with SetGPUSubmitter stays.
func (t *Tree) connectGPU() {
	if t.gpuSubmit != nil && !t.gpuAuto {
		return
	}
	p := t.platform
	if p == nil {
		p = unwrapPlatform(t.text)
	}
	if s, ok := p.(driver.GPUSubmitter); ok {
		t.gpuSubmit, t.gpuAuto = s.SubmitGPU, true
	}
}
