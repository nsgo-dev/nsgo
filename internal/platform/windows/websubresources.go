//go:build windows

package windows

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// restrictSubresources refuses, with a 403 and an empty body, every request of the view's pages that WebConfig.Subresources does not allow, but the top level's document. WebView2 raises WebResourceRequested for http, https and ws requests and the schemes the app serves, never for data: and blob: URLs, which it loads whatever the policy says.
func (wv *webView) restrictSubresources() {
	policy := wv.config.Subresources
	if policy == nil {
		return
	}
	web := wv.web
	// WebView2 raises WebResourceRequested for a frame's and a worker's requests only through a filter of ICoreWebView2_22 that names their sources; an older runtime raises it for every frame's.
	if web22 := web.query(&iidWeb22); web22 != nil {
		const allSources = 0xFFFFFFFF // COREWEBVIEW2_WEB_RESOURCE_REQUEST_SOURCE_KINDS_ALL
		ffi.Web22AddWebResourceRequestedFilterWithRequestSourceKinds(web22.ptr(), wide("*"), webResourceContextAll, allSources)
		web22.release()
	} else {
		ffi.WebAddWebResourceRequestedFilter(web.ptr(), wide("*"), webResourceContextAll)
	}
	web.subscribe(webAddWebResourceRequested, newHandler(&iidWebResourceRequested, func(_ uintptr, args unsafe.Pointer) {
		if wv.closed || wv.web != web || wv.env == nil {
			return
		}
		a := (*comObject)(args)
		var request *comObject
		if failed(ffi.ResourceArgsGetRequest(a.ptr(), unsafe.Pointer(&request))) || request == nil {
			return
		}
		uri := request.getString(requestGetUri)
		request.release()
		var context int32
		ffi.ResourceArgsGetContext(a.ptr(), &context)
		if context == webResourceContextDocument && uri == wv.topURL || policy.Allows(uri) {
			return
		}
		wv.respondResource(a, &driver.WebSchemeResponse{Status: 403}, "")
	}))
}
