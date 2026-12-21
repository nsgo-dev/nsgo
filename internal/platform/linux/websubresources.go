//go:build linux && !android

package linux

import (
	"os"
	"strconv"
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

var (
	// filterStore keeps the filters it compiles in a directory of the process's own, from which each is removed once its page holds it.
	filterStore = sync.OnceValue(func() uintptr {
		dir, err := os.MkdirTemp("", "nsgo-webkit-filters-")
		if err != nil {
			return 0
		}
		return ffi.WebkitUserContentFilterStoreNew(cstr(dir))
	})
	filters int
)

// restrictSubresources compiles p into a WebKitUserContentFilter, WebKit's content rules, and adds it to the page's content manager, holding back the page's load until then. WebKit blocks the loads it refuses in its web process, as they start. A filter that does not compile loads nothing and reports an error, rather than letting the page load everything.
func (w *window) restrictSubresources(v *view, p *driver.WebSubresources) {
	wv := v.web
	store := filterStore()
	fail := func(message string) {
		w.report(v, driver.Event{Kind: driver.EventError, ID: v.id, Text: "nsgo: the web view's subresource rules do not compile: " + message})
	}
	wv.ruling = true
	if store == 0 {
		fail("no directory to compile them in")
		return
	}
	filters++
	id := "nsgo-subresources-" + strconv.Itoa(filters)
	rules := p.ContentRules()
	source := ffi.GBytesNew(unsafe.Pointer(unsafe.StringData(rules)), uintptr(len(rules)))
	widget := wv.widget
	ffi.WebkitUserContentFilterStoreSave(store, cstr(id), source, 0, cbAsync, async(func(_, result uintptr) {
		var gerr uintptr
		filter := ffi.WebkitUserContentFilterStoreSaveFinish(store, result, uintptr(unsafe.Pointer(&gerr)))
		ffi.WebkitUserContentFilterStoreRemove(store, cstr(id), 0, 0, 0)
		pw, pv := webPageOf(widget)
		if pv != v {
			if filter != 0 {
				ffi.WebkitUserContentFilterUnref(filter)
			}
			if gerr != 0 {
				ffi.GErrorFree(gerr)
			}
			return
		}
		if filter == 0 {
			message := "WebKit gave no reason"
			if gerr != 0 {
				message = gErrorMessage(gerr)
				ffi.GErrorFree(gerr)
			}
			fail(message)
			return
		}
		ffi.WebkitUserContentManagerAddFilter(wv.content, filter)
		ffi.WebkitUserContentFilterUnref(filter)
		wv.ruling = false
		if wv.pending {
			pw.loadWeb(pv)
		}
	}))
	ffi.GBytesUnref(source)
}
