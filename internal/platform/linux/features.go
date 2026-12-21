//go:build linux && !android

package linux

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

type shaderOps struct {
	setShader       func(*window, *view, *driver.Shader)
	setEffect       func(*window, *view, *driver.Shader)
	startTransition func(*window, *view)
	redrawEffect    func(*window, *view)
	changedShaders  func(*window)
	staleEffects    func(*window)
	snapshotEffect  func(*window, *view, uintptr) bool
	effectArea      func(*window, *view) driver.Bounds
	release         func(*window, *view)
}

type canvasOps struct {
	setCanvas       func(*window, *view, *driver.Drawing)
	changedCanvases func(*window)
	snapshotCanvas  func(*window, *view, uintptr, float64, float64)
	releaseView     func(*view)
}

type videoOps struct {
	configure    func(*window, *view, *driver.VideoConfig)
	seek         func(*view, time.Duration)
	stopProgress func(*window, *view)
	close        func(*window, *view)
}

type webViewOps struct {
	configure  func(*window, *view, *driver.WebConfig)
	command    func(*window, *view, driver.WebCommand, string, any)
	background func(*window, *view)
	cookies    func(*window, uint32, driver.WebCookiesRequest)
	focused    func(*window) *view
	edit       func(*window, driver.MenuRole) bool
	close      func(*window, *view)
}

type nativeOps struct {
	configure      func(*window, *view, *driver.NativeConfig)
	command        func(*view, string, any)
	changedNatives func(*window)
	closeView      func(*window, *view)
	closeAll       func(*window)
}

type gpuOps struct {
	set      func(*window, *view, driver.GPUViewConfig)
	close    func(*window, *view)
	closeAll func(*window)
}

var (
	shaderOnce sync.Once
	videoOnce  sync.Once
	webOnce    sync.Once
	gpuOnce    sync.Once

	shaders  atomic.Pointer[shaderOps]
	canvases atomic.Pointer[canvasOps]
	videos   atomic.Pointer[videoOps]
	webViews atomic.Pointer[webViewOps]
	natives  atomic.Pointer[nativeOps]
	gpus     atomic.Pointer[gpuOps]
)

func (*window) EnableShaders() {
	shaderOnce.Do(func() {
		cbShaderRender = ffi.ShaderRenderCallback(shaderRenderCallback)
		cbShaderUnrealize = ffi.ShaderUnrealizeCallback(shaderUnrealizeCallback)
		shaders.Store(&shaderOps{
			setShader:       (*window).setShader,
			setEffect:       (*window).setEffect,
			startTransition: (*window).startTransition,
			redrawEffect:    (*window).redrawEffect,
			changedShaders:  (*window).changedShaders,
			staleEffects:    (*window).staleEffects,
			snapshotEffect: func(w *window, v *view, cur uintptr) bool {
				e := w.effectOn(v)
				return e != nil && (w.backdropStop == nil || w.backdropPath[v] == nil) && w.snapshotEffect(e, v, cur)
			},
			effectArea: (*window).effectArea,
			release: func(w *window, v *view) {
				w.endEffect(v)
				if v.shader != nil {
					w.unhost(v, &v.shader.hosted)
					v.shader = nil
					w.keyframeChanged(v)
				}
			},
		})
	})
}

func (*window) EnableCanvas() {
	if canvases.Load() != nil {
		return
	}
	canvases.Store(&canvasOps{
		setCanvas: func(w *window, v *view, d *driver.Drawing) {
			w.setCanvas(v, d)
			w.setCanvasParts(v, d.Nodes)
		},
		changedCanvases: (*window).changedCanvases,
		snapshotCanvas:  (*window).snapshotCanvas,
		releaseView: func(v *view) {
			v.releaseCanvasParts()
			v.canvas.raster.release()
			v.canvas.raster = nil
		},
	})
}

func (*window) EnableVideo() {
	videoOnce.Do(func() {
		cbVideoPrepared = ffi.VideoPreparedCallback(videoPreparedCallback)
		cbVideoPlaying = ffi.VideoPlayingCallback(videoPlayingCallback)
		cbVideoSize = ffi.VideoSizeCallback(videoSizeCallback)
		cbVideoContents = ffi.VideoContentsCallback(videoContentsCallback)
		cbVideoEnded = ffi.VideoEndedCallback(videoEndedCallback)
		cbVideoError = ffi.VideoErrorCallback(videoErrorCallback)
		cbVideoProgress = ffi.VideoProgressCallback(videoProgressCallback)
		cbVideoLoadTimeout = ffi.VideoLoadTimeoutCallback(videoLoadTimeoutCallback)
		videos.Store(&videoOps{
			configure: (*window).configureVideo,
			seek: func(v *view, d time.Duration) {
				if v.video != nil {
					v.video.seek(d)
				}
			},
			stopProgress: func(w *window, v *view) {
				if v.video != nil {
					w.stopProgress(v.video)
					w.stopLoadTimeout(v.video)
				}
			},
			close: func(w *window, v *view) {
				if v.video != nil {
					w.closeVideo(v)
				}
			},
		})
	})
}

func (*window) EnableWebView() {
	webOnce.Do(func() {
		cbWebLoadChanged = ffi.WebLoadChangedCallback(webLoadChangedCallback)
		cbWebLoadFailed = ffi.WebLoadFailedCallback(webLoadFailedCallback)
		cbWebProcessTerminated = ffi.WebProcessTerminatedCallback(webProcessTerminatedCallback)
		cbWebNavigationChanged = ffi.WebNavigationChangedCallback(webNavigationChangedCallback)
		cbWebHistoryChanged = ffi.WebHistoryChangedCallback(webHistoryChangedCallback)
		cbWebResourceStarted = ffi.WebResourceStartedCallback(webResourceStartedCallback)
		cbWebPolicy = ffi.WebPolicyCallback(webPolicyCallback)
		cbWebCreate = ffi.WebCreateCallback(webCreateCallback)
		cbWebPermission = ffi.WebPermissionCallback(webPermissionCallback)
		cbWebMessage = ffi.WebMessageCallback(webMessageCallback)
		cbWebMap = ffi.WebMapCallback(webMapCallback)
		cbWebFocusIn = ffi.WebFocusInCallback(webFocusInCallback)
		cbWebFocusOut = ffi.WebFocusOutCallback(webFocusOutCallback)
		cbWebKey = ffi.WebKeyCallback(webKeyCallback)
		cbWebButton = ffi.WebButtonCallback(webButtonCallback)
		cbWebMotion = ffi.WebMotionCallback(webMotionCallback)
		cbWebScroll = ffi.WebScrollCallback(webScrollCallback)
		cbWebScrollBegin = ffi.WebScrollBeginCallback(webScrollBeginCallback)
		cbWebScrollEnd = ffi.WebScrollEndCallback(webScrollEndCallback)
		cbWebScrollDecelerate = ffi.WebScrollDecelerateCallback(webScrollDecelerateCallback)
		cbWebDownloadStarted = ffi.WebDownloadStartedCallback(webDownloadStartedCallback)
		cbWebDownloadDestination = ffi.WebDownloadDestinationCallback(webDownloadDestinationCallback)
		cbWebDownloadReceived = ffi.WebDownloadReceivedCallback(webDownloadReceivedCallback)
		cbWebDownloadFinished = ffi.WebDownloadFinishedCallback(webDownloadFinishedCallback)
		cbWebDownloadFailed = ffi.WebDownloadFailedCallback(webDownloadFailedCallback)
		cbWebScheme = ffi.WebSchemeCallback(webSchemeCallback)
		webViews.Store(&webViewOps{
			configure:  (*window).configureWeb,
			command:    (*window).webCommand,
			background: (*window).webBackground,
			cookies:    (*window).webCookies,
			focused:    (*window).focusedWebView,
			edit:       (*window).webEdit,
			close: func(w *window, v *view) {
				if v.web != nil {
					w.closeWeb(v)
				}
			},
		})
	})
}

func (*window) EnableNative() {
	if natives.Load() != nil {
		return
	}
	natives.Store(&nativeOps{
		configure: (*window).configureNative,
		command: func(v *view, name string, data any) {
			if v.native != nil && v.native.comp != nil {
				v.native.comp.Command(name, data)
			}
		},
		changedNatives: (*window).changedNatives,
		closeView: func(w *window, v *view) {
			if v.native != nil {
				w.closeNative(v)
			}
		},
		closeAll: (*window).closeNatives,
	})
}

func (w *window) focusedWeb() *view {
	if wh := webViews.Load(); wh != nil {
		return wh.focused(w)
	}
	return nil
}

func (*window) EnableGPU() {
	gpuOnce.Do(func() {
		cbGPURealize = ffi.GpuRealizeCallback(gpuRealizeCallback)
		cbGPUResize = ffi.GpuResizeCallback(gpuResizeCallback)
		cbGPURender = ffi.GpuRenderCallback(gpuRenderCallback)
		cbGPUUnrealize = ffi.GpuUnrealizeCallback(gpuUnrealizeCallback)
		cbGPUFlush = ffi.GpuFlushCallback(gpuFlushCallback)
		gpus.Store(&gpuOps{
			set:      (*window).setGPU,
			close:    (*window).closeGPU,
			closeAll: (*window).closeAllGPU,
		})
	})
}
