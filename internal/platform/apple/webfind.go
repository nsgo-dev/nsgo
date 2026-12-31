//go:build darwin

package apple

import (
	"errors"
	"runtime"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// Find selects a match of find in the page and calls done once with what it found. WebKit's public API tells only whether there is a match; findMarked counts them too where it may. Call it on the main thread.
func (w *Web) Find(find driver.WebFind, done func(driver.WebFindResult, error)) {
	switch {
	case w.web == 0:
		done(driver.WebFindResult{}, errors.New("apple: the web view has no page"))
		return
	case find.Text == "":
		w.endFind()
		done(driver.WebFindResult{}, nil)
		return
	case w.findMarked(find, done):
		return
	}
	w.findPublic(find, done)
}

// findPublic is Find through WebKit's public API, which selects the match without marking the others.
func (w *Web) findPublic(find driver.WebFind, done func(driver.WebFindResult, error)) {
	const method = "findString:withConfiguration:completionHandler:"
	if !responds(w.web, method) {
		done(driver.WebFindResult{}, errors.New(driver.NoWebFind))
		return
	}
	options := objc.ID(Class("WKFindConfiguration")).Send(sel("new"))
	defer options.Send(sel("release"))
	options.Send(sel("setBackwards:"), find.Backward)
	options.Send(sel("setCaseSensitive:"), find.MatchCase)
	options.Send(sel("setWraps:"), true)
	answer := objcblock.New(func(_ objc.Block, result objc.ID) {
		found := driver.WebFindResult{Found: result != 0 && objc.Send[bool](result, sel("matchFound"))}
		if !found.Found || runtime.GOOS != "ios" {
			done(found, nil)
			return
		}
		w.showSelection(func() { done(found, nil) })
	})
	defer answer.Release()
	w.web.Send(sel(method), NSString(find.Text), options, answer)
}

// showSelectionJS scrolls the page, and the boxes around the selection that scroll by themselves, until the selection is in sight. What is in sight already stays where it is.
const showSelectionJS = `(() => {
	const selection = getSelection()
	if (!selection.rangeCount) return
	const range = selection.getRangeAt(0), start = range.startContainer
	const box = () => {
		const r = range.getBoundingClientRect()
		if (r.width || r.height) return r
		// The text of a field has no box of its own in the page.
		const node = start.childNodes[range.startOffset] || start
		return (node.nodeType === Node.ELEMENT_NODE ? node : node.parentElement || node.host).getBoundingClientRect()
	}
	// away is how far to scroll what shows from low to high for the match to stand in its middle, and 0 when the match is in sight.
	const away = (from, to, low, high) => from >= low && to <= high ? 0 : (from + to - low - high) / 2
	const root = document.scrollingElement
	for (let e = start; e; e = e.parentNode || e.host) {
		if (e.nodeType !== Node.ELEMENT_NODE || e === root || e === document.body || e === document.documentElement) continue
		const style = getComputedStyle(e), scrolls = (overflow) => overflow === "auto" || overflow === "scroll"
		const r = box(), top = e.getBoundingClientRect().top + e.clientTop, left = e.getBoundingClientRect().left + e.clientLeft
		const y = scrolls(style.overflowY) ? away(r.top, r.bottom, top, top + e.clientHeight) : 0
		const x = scrolls(style.overflowX) ? away(r.left, r.right, left, left + e.clientWidth) : 0
		if (x || y) e.scrollBy({left: x, top: y, behavior: "instant"})
	}
	const r = box(), view = visualViewport
	const y = away(r.top, r.bottom, view.offsetTop, view.offsetTop + view.height), x = away(r.left, r.right, view.offsetLeft, view.offsetLeft + view.width)
	if (x || y) scrollBy({left: x, top: y, behavior: "instant"})
})()`

// showSelection scrolls the page's selection into sight and calls done, which WebKit's search leaves to the app on iOS. The script runs apart from the page's own, which can neither change nor see it.
func (w *Web) showSelection(done func()) {
	if w.web == 0 {
		done()
		return
	}
	answer := objcblock.New(func(objc.Block, objc.ID, objc.ID) { done() })
	defer answer.Release()
	w.web.Send(sel("evaluateJavaScript:inFrame:inContentWorld:completionHandler:"), NSString(showSelectionJS), objc.ID(0), objc.ID(Class("WKContentWorld")).Send(sel("defaultClientWorld")), answer)
}
