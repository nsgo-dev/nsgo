//go:build darwin

package apple

import (
	"strconv"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// ruleLists counts the content rule lists compiled, naming each.
var ruleLists int

// restrictSubresources compiles p into a WKContentRuleList and adds it to the view's content controller, holding back the page's load until then. WebKit blocks the loads it refuses in its web process, as they start. A list that does not compile loads nothing and reports an error, rather than letting the page load everything.
func (w *Web) restrictSubresources(p *driver.WebSubresources) {
	w.ruling = true
	ruleLists++
	id := "nsgo-subresources-" + strconv.Itoa(ruleLists)
	store := ffi.GetID(objc.ID(Class("WKContentRuleListStore")), sel("defaultStore"))
	web := w.web
	done := objcblock.New(func(_ objc.Block, list, failure objc.ID) {
		ffi.Send(list, sel("retain"))
		ffi.Send(failure, sel("retain"))
		OnMain(func() {
			defer ffi.Send(list, sel("release"))
			defer ffi.Send(failure, sel("release"))
			// WebKit calls the handler without checking it, so it takes one that does nothing.
			removed := objcblock.New(func(objc.Block, objc.ID) {})
			ffi.SendIDBlock(store, sel("removeContentRuleListForIdentifier:completionHandler:"), NSString(id), removed)
			ffi.BlockRelease(removed)
			if w.web != web {
				return
			}
			w.ruling = false
			if list == 0 {
				w.deferred = nil
				w.Dispatch(driver.Event{Kind: driver.EventError, Text: "nsgo: the web view's subresource rules do not compile: " + GoString(ffi.GetID(failure, sel("localizedDescription")))})
				return
			}
			ffi.SendID(ffi.GetID(ffi.GetID(web, sel("configuration")), sel("userContentController")), sel("addContentRuleList:"), list)
			if src := w.deferred; src != nil {
				w.deferred = nil
				w.load(*src)
			}
		})
	})
	defer ffi.BlockRelease(done)
	ffi.SendIDIDBlock(store, sel("compileContentRuleListForIdentifier:encodedContentRuleList:completionHandler:"), NSString(id), NSString(p.ContentRules()), done)
}
