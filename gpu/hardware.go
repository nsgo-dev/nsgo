package gpu

import (
	"errors"
	"fmt"
	"image"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// HardwareRenderer hosts a hardware GPU device with no window, for offscreen rendering and readback in a process that mounts no View: Metal on macOS and iOS, OpenGL or Direct3D 11 on Windows, OpenGL on Linux. NewComputeRenderer makes one for compute passes and ray queries, which may run on Vulkan and draw nothing. Like SoftwareRenderer, it needs no core.Scope and no engine: create resources on its Device with a nil scope and close them, or the renderer, yourself.
//
// A renderer and its Device belong to one goroutine at a time, as a view's Device belongs to the engine goroutine. To draw on several goroutines at once, make a renderer for each: every renderer has its own queue on the GPU.
//
// The GPU runs submitted frames while the goroutine records the next. Device.ReadTexture, ReadBuffer and ReadSurface callbacks, pass timings and errors arrive in WaitIdle, on the goroutine that calls it, so the goroutine that renders gets the pixels:
//
//	var pixels []byte
//	dev.ReadTexture(target, gpu.TextureRegion{}, func(rgba []byte, err error) { pixels = rgba })
//	r.WaitIdle()
//
// The same code runs on a SoftwareRenderer, whose callbacks arrive before ReadTexture returns unless pipelining is enabled.
type HardwareRenderer struct {
	backend driver.GPUHeadless
	dev     *Device

	mu     sync.Mutex
	events []*driver.GPUEvent // what the backend reported since the last WaitIdle
	errs   rendererErrors
	closed bool
}

// NewHardwareRenderer creates a hardware GPU renderer whose surface is width by height pixels of FormatRGBA8Unorm, with an optional depthFormat (such as FormatDepth24Plus) and DefaultFramesInFlight ring-buffer slots. The program must link the host's backend: NSGo apps and nsgotest do, and any other program imports package gpu/headless for its side effect. On a machine with no hardware GPU, or a target with no headless backend, it returns an Error with ErrUnsupported: fall back to NewSoftwareRenderer.
//
// Its Device always runs render passes. Ray queries run on it only where the drawing API has them: for those, or for compute alone, NewComputeRenderer picks the device that computes best.
func NewHardwareRenderer(width, height int, depthFormat TextureFormat) (*HardwareRenderer, error) {
	if width <= 0 || height <= 0 {
		return nil, Error{Code: ErrInvalidDescriptor, Message: fmt.Sprintf("renderer size %dx%d must be positive", width, height)}
	}
	if depthFormat != FormatUndefined && !depthFormat.IsDepth() {
		return nil, Error{Code: ErrInvalidDescriptor, Message: fmt.Sprintf("%s is not a depth format", depthFormat)}
	}
	host, ok := driver.GPUHeadlessHost.(driver.GPUHeadlessMaker)
	if !ok {
		return nil, noHeadlessHost("draws")
	}
	r := &HardwareRenderer{}
	backend, err := host.NewGPUHeadless(headlessConfig(depthFormat), width, height, r.receive)
	if err != nil {
		return nil, Error{Code: ErrUnsupported, Message: "no hardware GPU device: " + err.Error(), Cause: err}
	}
	r.attach(backend, depthFormat)
	return r, nil
}

// NewComputeRenderer creates a hardware GPU renderer for compute passes and ray queries, which has no surface to draw into. It takes the API that computes best on the host, which may not draw: Metal on macOS and iOS; Vulkan on Windows and Linux, with ray queries where the GPU traces them, falling back to the device NewHardwareRenderer makes; Vulkan on Android. Its Device's SupportsRenderPasses and SupportsRayQuery tell which it got. A program links the host's backend as for NewHardwareRenderer. On a machine with no hardware GPU that runs compute passes, or a target with no headless backend, it returns an Error with ErrUnsupported: fall back to NewSoftwareRenderer.
func NewComputeRenderer() (*HardwareRenderer, error) {
	host, ok := driver.GPUHeadlessHost.(driver.GPUHeadlessComputeMaker)
	if !ok {
		return nil, noHeadlessHost("computes")
	}
	r := &HardwareRenderer{}
	backend, err := host.NewGPUHeadlessCompute(headlessConfig(FormatUndefined), r.receive)
	if err != nil {
		return nil, Error{Code: ErrUnsupported, Message: "no hardware GPU device: " + err.Error(), Cause: err}
	}
	if ready := backend.Ready(); !ready.Features.Compute {
		backend.Release()
		return nil, Error{Code: ErrUnsupported, Message: fmt.Sprintf("the hardware GPU runs no compute passes on %s", ready.Adapter.API)}
	}
	r.attach(backend, FormatUndefined)
	return r, nil
}

// noHeadlessHost is the error of a program whose backend, if it links one, makes no device of no view that does what is asked.
func noHeadlessHost(does string) Error {
	if driver.GPUHeadlessHost != nil {
		return Error{Code: ErrUnsupported, Message: "this target has no hardware GPU device without a view that " + does}
	}
	return Error{Code: ErrUnsupported, Message: "the program links no GPU backend: import github.com/nsgo-dev/nsgo/gpu/headless"}
}

func headlessConfig(depthFormat TextureFormat) driver.GPUViewConfig {
	return driver.GPUViewConfig{
		ColorFormat:    driver.GPUFormatRGBA8Unorm,
		DepthFormat:    driver.GPUTextureFormat(depthFormat),
		SampleCount:    1,
		FramesInFlight: DefaultFramesInFlight,
	}
}

// attach makes r's Device of backend's.
func (r *HardwareRenderer) attach(backend driver.GPUHeadless, depthFormat TextureFormat) {
	ready := backend.Ready()
	dev := newDevice(
		nil,
		nil,
		ready.Generation,
		ready.Width,
		ready.Height,
		TextureFormat(ready.SurfaceFormat),
		ColorSpace(ready.SurfaceColorSpace),
		DefaultFramesInFlight,
		limitsFromDriver(ready.Limits),
		featuresFromDriver(ready.Features),
		compressedFormatsFromDriver(ready.Features),
		adapterFromDriver(ready.Adapter),
	)
	dev.formatUsages = ready.Features.FormatUsages
	dev.surfaceSamples = 1
	dev.surfaceDepth = depthFormat
	dev.onError = r.fail
	dev.submitFn = backend.Submit
	r.backend, r.dev = backend, dev
}

// receive keeps what the backend reports, from any goroutine, for WaitIdle to deliver; a finished frame releases its FrameFence at once.
func (r *HardwareRenderer) receive(ev *driver.GPUEvent) {
	if ev == nil {
		return
	}
	if ev.Kind == driver.GPUEventFrameComplete {
		r.dev.completeFence(ev.FenceID)
		return
	}
	r.mu.Lock()
	r.events = append(r.events, ev)
	r.mu.Unlock()
}

func (r *HardwareRenderer) fail(err Error) {
	r.mu.Lock()
	r.errs.add(err)
	r.mu.Unlock()
}

// rendererErrors keeps the first error a renderer reported, usually the cause, beside the latest, usually what it led to: a pipeline that fails to compile is reported once, and every later draw with it as a pipeline that does not exist (#4253).
type rendererErrors struct {
	first, last error
}

func (e *rendererErrors) add(err error) {
	if e.first == nil {
		e.first = err
	}
	e.last = err
}

// get returns nil, the one error reported, or the first and the latest joined, the first first.
func (e *rendererErrors) get() error {
	if e.first == nil || e.last.Error() == e.first.Error() {
		return e.last
	}
	return errors.Join(e.first, e.last)
}

// Device returns the renderer's Device.
func (r *HardwareRenderer) Device() *Device { return r.dev }

// WaitIdle blocks until the GPU has finished every frame submitted, then runs the callbacks of the readbacks they made on the calling goroutine and records their errors for LastError.
func (r *HardwareRenderer) WaitIdle() {
	r.mu.Lock()
	closed := r.closed
	r.mu.Unlock()
	if !closed {
		r.backend.Wait()
	}
	r.deliver()
}

// deliver hands the device what the backend reported.
func (r *HardwareRenderer) deliver() {
	r.mu.Lock()
	events := r.events
	r.events = nil
	r.mu.Unlock()
	for _, ev := range events {
		switch ev.Kind {
		case driver.GPUEventReadback:
			r.dev.completeReadback(ev.ReadbackID, ev.Pixels, ev.Message)
		case driver.GPUEventTextureSource:
			r.dev.completeTextureSource(ev)
		case driver.GPUEventPassTimings:
			r.dev.completePassTimings(ev.PassTimings)
		case driver.GPUEventError:
			r.fail(Error{Code: ErrorCode(ev.ErrorCode), Message: ev.Message})
		case driver.GPUEventDeviceLost:
			r.fail(Error{Code: ErrDeviceLost, Message: ev.Message})
			r.dev.invalidate(DeviceLostReason(ev.LostReason), ev.Message)
		}
	}
}

// Image reads the renderer's surface back as an independent RGBA image, waiting for the GPU.
func (r *HardwareRenderer) Image() (*image.RGBA, error) {
	var (
		img *image.RGBA
		err error
	)
	w, h := r.dev.SurfaceSize()
	r.dev.ReadSurface(func(rgba []byte, e error) {
		if e != nil {
			err = e
			return
		}
		img = &image.RGBA{Pix: rgba, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
	})
	r.WaitIdle()
	if img == nil && err == nil {
		err = Error{Code: ErrFailed, Message: "the surface was not read back"}
	}
	return img, err
}

// PassTimings returns the per-pass timings measured during the most recent frame WaitIdle delivered.
func (r *HardwareRenderer) PassTimings() []PassTiming {
	return r.dev.LastPassTimings()
}

// LastError returns the last error the device reported: a GPU failure WaitIdle delivered, or a validation error found while recording, such as a pipeline RenderPass.SetPipeline refused. When another error came first, it returns both joined, the first first, as the first is usually the cause, such as the shader compile error behind every later draw's missing pipeline.
func (r *HardwareRenderer) LastError() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.errs.get()
}

// Close waits for the frames submitted, delivers their readbacks, and releases the device and every resource made on it; the Device is lost afterwards. It is safe to call more than once.
func (r *HardwareRenderer) Close() {
	r.mu.Lock()
	closed := r.closed
	r.mu.Unlock()
	if closed {
		return
	}
	r.WaitIdle()
	// The device is lost before the backend goes, so a callback that reads again fails rather than submitting to it.
	r.dev.invalidate(LostDestroyed, "renderer closed")
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()
	r.backend.Release()
}
