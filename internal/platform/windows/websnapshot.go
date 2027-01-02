//go:build windows

package windows

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// webSnapshotRequest is a WebSnapshot command's Data as the web view keeps it until its controller exists.
type webSnapshotRequest struct {
	count uint32
	opts  driver.WebSnapshot
}

// answer dispatches a request's answer, which no event mask holds back.
func (wv *webView) answer(e driver.Event) {
	if wv.dispatch != nil {
		wv.dispatch(e)
		return
	}
	wv.w.engine.Dispatch(e)
}

// snapshot serializes page captures on the web view so concurrent captureBeyondViewport, clip.scale, and printToPDF DevTools calls do not contend on Chromium's viewport and emulation state.
func (wv *webView) snapshot(req *webSnapshotRequest) {
	wv.snapshotQueue = append(wv.snapshotQueue, req)
	if !wv.snapshotBusy {
		wv.pumpSnapshots()
	}
}

func (wv *webView) failQueuedSnapshots() {
	wv.snapshotBusy = false
	queued := wv.snapshotQueue
	wv.snapshotQueue = nil
	for _, req := range queued {
		wv.noPage(req)
	}
}

func (wv *webView) pumpSnapshots() {
	wv.snapshotBusy = true
	for len(wv.snapshotQueue) > 0 {
		req := wv.snapshotQueue[0]
		wv.snapshotQueue[0] = nil
		wv.snapshotQueue = wv.snapshotQueue[1:]
		gen := wv.processGen
		done := false
		inStart := true
		finish := func(data []byte, err error) {
			if done {
				return
			}
			done = true
			wv.answer(driver.CaptureResult(req.count, data, err))
			if inStart || wv.closed || wv.processGen != gen {
				return
			}
			wv.pumpSnapshots()
		}
		wv.startSnapshot(req, finish)
		inStart = false
		if !done {
			return
		}
		if wv.closed || wv.processGen != gen {
			return
		}
	}
	wv.snapshotBusy = false
}

// startSnapshot renders the page through the DevTools protocol: as a PDF with printPDF, else with Page.captureScreenshot, at the window's scale: its viewport, or with FullPage the whole document, which captureBeyondViewport lays out past the viewport. WebView2 renders only a page it shows, so a view NSGo hides, one with no size or outside its window's visible part, answers with an error rather than waiting for a frame that never comes.
func (wv *webView) startSnapshot(req *webSnapshotRequest, finish func([]byte, error)) {
	fail := func(err error) { finish(nil, err) }
	if req.opts.PDF {
		wv.printPDF(finish)
		return
	}
	if !wv.shown {
		fail(errors.New("windows: WebView2 renders only a web view it shows"))
		return
	}
	capture := func(params string) {
		wv.devTools("Page.captureScreenshot", params, "render its page", func(data string, err error) {
			if err != nil {
				fail(err)
				return
			}
			png, err := devToolsData(data)
			finish(png, err)
		})
	}
	if !req.opts.FullPage && !driver.WebSnapshotWidthValid(req.opts.Width) {
		capture(`{"format":"png"}`)
		return
	}
	wv.devTools("Page.getLayoutMetrics", "{}", "measure its page", func(data string, err error) {
		if err != nil {
			fail(err)
			return
		}
		params, err := snapshotCaptureParams(data, req.opts)
		if err != nil {
			fail(err)
			return
		}
		capture(params)
	})
}

// snapshotCaptureParams builds Page.captureScreenshot's JSON parameters from Page.getLayoutMetrics's answer, scaling down via clip.scale when opts.Width is narrower than the captured width.
func snapshotCaptureParams(metrics string, opts driver.WebSnapshot) (string, error) {
	if opts.FullPage {
		size, err := cssContentSize(metrics)
		if err != nil {
			return "", err
		}
		scale := driver.WebSnapshotScale(float64(size.Width), opts.Width)
		return fmt.Sprintf(`{"format":"png","captureBeyondViewport":true,"clip":{"x":0,"y":0,"width":%g,"height":%g,"scale":%g}}`, size.Width, size.Height, scale), nil
	}
	vp, err := cssVisualViewport(metrics)
	if err != nil {
		return "", err
	}
	scale := driver.WebSnapshotScale(vp.width, opts.Width)
	if scale >= 1 {
		return `{"format":"png"}`, nil
	}
	return fmt.Sprintf(`{"format":"png","clip":{"x":%g,"y":%g,"width":%g,"height":%g,"scale":%g}}`, vp.x, vp.y, vp.width, vp.height, scale), nil
}

type cssViewport struct {
	x, y, width, height float64
}

// cssVisualViewport reads the visible viewport's CSS rectangle from Page.getLayoutMetrics's answer.
func cssVisualViewport(metrics string) (cssViewport, error) {
	var m struct {
		Visual struct {
			PageX        float64 `json:"pageX"`
			PageY        float64 `json:"pageY"`
			ClientWidth  float64 `json:"clientWidth"`
			ClientHeight float64 `json:"clientHeight"`
		} `json:"cssVisualViewport"`
		Layout struct {
			PageX        float64 `json:"pageX"`
			PageY        float64 `json:"pageY"`
			ClientWidth  float64 `json:"clientWidth"`
			ClientHeight float64 `json:"clientHeight"`
		} `json:"cssLayoutViewport"`
	}
	if err := json.Unmarshal([]byte(metrics), &m); err != nil {
		return cssViewport{}, err
	}
	if m.Visual.ClientWidth > 0 && m.Visual.ClientHeight > 0 {
		return cssViewport{x: m.Visual.PageX, y: m.Visual.PageY, width: m.Visual.ClientWidth, height: m.Visual.ClientHeight}, nil
	}
	if m.Layout.ClientWidth > 0 && m.Layout.ClientHeight > 0 {
		return cssViewport{x: m.Layout.PageX, y: m.Layout.PageY, width: m.Layout.ClientWidth, height: m.Layout.ClientHeight}, nil
	}
	return cssViewport{}, errors.New("windows: the web view's page has no size")
}

// devToolsData reads the bytes a DevTools method answers with.
func devToolsData(answer string) ([]byte, error) {
	var file struct {
		Data []byte `json:"data"`
	}
	err := json.Unmarshal([]byte(answer), &file)
	return file.Data, err
}

// printPDF has Page.printToPDF print the whole document on one page of its size, with the styles of the screen rather than those for paper, as WebKit's PDFs of a page are on Apple platforms.
func (wv *webView) printPDF(done func([]byte, error)) {
	wv.devTools("Page.getLayoutMetrics", "{}", "measure its page", func(data string, err error) {
		if err != nil {
			done(nil, err)
			return
		}
		size, err := cssContentSize(data)
		if err != nil {
			done(nil, err)
			return
		}
		wv.devTools("Emulation.setEmulatedMedia", `{"media":"screen"}`, "print with the screen's styles", func(_ string, err error) {
			if err != nil {
				done(nil, err)
				return
			}
			wv.devTools("Page.printToPDF", pdfParams(size), "print its page", func(data string, err error) {
				wv.devTools("Emulation.setEmulatedMedia", `{"media":""}`, "go back to its own styles", func(string, error) {})
				if err != nil {
					done(nil, err)
					return
				}
				done(devToolsData(data))
			})
		})
	})
}

// pdfParams are Page.printToPDF's for a document of size, in CSS pixels, on one page without margins. Paper is measured in inches of 96 CSS pixels, and one more pixel keeps a rounded height from starting a second page.
func pdfParams(size driver.Size) string {
	const inch = 96
	return fmt.Sprintf(`{"printBackground":true,"marginTop":0,"marginBottom":0,"marginLeft":0,"marginRight":0,"paperWidth":%g,"paperHeight":%g}`, float64(size.Width)/inch, (float64(size.Height)+1)/inch)
}

// cssContentSize reads the document's size in CSS pixels from Page.getLayoutMetrics's answer.
func cssContentSize(metrics string) (driver.Size, error) {
	var m struct {
		CSS struct {
			Width  float64 `json:"width"`
			Height float64 `json:"height"`
		} `json:"cssContentSize"`
	}
	if err := json.Unmarshal([]byte(metrics), &m); err != nil {
		return driver.Size{}, err
	}
	if m.CSS.Width <= 0 || m.CSS.Height <= 0 {
		return driver.Size{}, errors.New("windows: the web view's page has no size")
	}
	return driver.Size{Width: driver.Points(m.CSS.Width), Height: driver.Points(m.CSS.Height)}, nil
}
