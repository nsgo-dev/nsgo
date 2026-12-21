//go:build darwin

package apple

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

var httpOnce, cacheOnce sync.Once

// EnableHTTP installs URLSession and configures imageload's disk cache on
// first use of images, audio, canvas images, custom cursors or menu icons.
func EnableHTTP(cacheDir string) {
	cacheOnce.Do(func() {
		enableHTTP()
		if cacheDir != "" {
			imageload.UseDiskCache(cacheDir)
		}
	})
}

// enableHTTP installs the in-memory transport without linking the image cache
// into apps that only check for updates.
func enableHTTP() {
	httpOnce.Do(func() {
		if imageload.HTTP == nil {
			imageload.HTTP = httpGet
		}
		if imageload.HTTPNoRedirect == nil {
			imageload.HTTPNoRedirect = httpGetNoRedirect
		}
	})
}

var urlSession struct {
	sync.Once
	id       objc.ID
	delegate objc.ID
}

// fileSession is EnableUpdateHTTP's URLSession for downloads, the same as session's but without its bound on a fetch's whole duration, which a large update's download may exceed while it keeps receiving.
var fileSession struct {
	sync.Once
	id objc.ID
}

var httpFileOnce sync.Once

// EnableUpdateHTTP installs URLSession for reading manifests and release
// notes into memory and streaming update packages to a file.
func EnableUpdateHTTP() {
	httpFileOnce.Do(func() {
		enableHTTP()
		if imageload.HTTPToFile == nil {
			imageload.HTTPToFile = httpGetToFile
		}
		if imageload.HTTPToFileNoRedirect == nil {
			imageload.HTTPToFileNoRedirect = httpGetToFileNoRedirect
		}
	})
}

var httpTasks struct {
	sync.Mutex
	byTask map[objc.ID]*httpTask
}

type httpTask struct {
	done            chan httpResult
	noRedirect      bool
	limit           int64
	resp            *imageload.Response
	body            []byte
	tooLarge        bool
	redirectStopped bool
	// dst is the file a 200 or 206 response's body streams to instead of body (httpGetToFile), file the open file and writeErr what writing it failed with.
	dst      string
	file     *os.File
	writeErr error
}

func httpTaskOf(task objc.ID) *httpTask {
	httpTasks.Lock()
	t := httpTasks.byTask[task]
	httpTasks.Unlock()
	return t
}

func parseHTTPResponse(response objc.ID) *imageload.Response {
	r := &imageload.Response{Header: imageload.Header{}}
	if response == 0 || !ffi.GetBoolOfSel(response, sel("respondsToSelector:"), sel("statusCode")) {
		return r
	}
	r.Status = ffi.GetInt(response, sel("statusCode"))
	fields := ffi.GetID(response, sel("allHeaderFields"))
	if fields == 0 {
		return r
	}
	keys := ffi.GetID(fields, sel("allKeys"))
	for i := range ffi.GetUint(keys, sel("count")) {
		k := ffi.GetIDOfUint(keys, sel("objectAtIndex:"), i)
		r.Header.Add(GoString(k), GoString(ffi.GetIDOfID(fields, sel("objectForKey:"), k)))
	}
	return r
}

const maxAppleInitCap = 4 << 20

// session is the downloads' URLSession: ephemeral, without a cache (imageload
// keeps its own under HTTP's rules), with request/resource timeouts and a data
// delegate that enforces response-body caps and skips 3xx redirect bodies for
// HTTPNoRedirect.
func session() objc.ID {
	urlSession.Do(func() {
		httpTasks.byTask = map[objc.ID]*httpTask{}
		class := RegisterClass("NsgoHTTPDelegate", Class("NSObject"),
			[]*objc.Protocol{ffi.GetProtocol("NSURLSessionDataDelegate")}, []objc.MethodDef{
				{Cmd: sel("URLSession:task:willPerformHTTPRedirection:newRequest:completionHandler:"),
					Fn: func(_ objc.ID, _ objc.SEL, _, task, response, proposed, handler objc.ID) {
						t := httpTaskOf(task)
						if t != nil && t.noRedirect {
							t.resp = parseHTTPResponse(response)
							t.redirectStopped = true
							CallBlock(handler, 0)
							return
						}
						CallBlock(handler, uintptr(proposed))
					}},
				{Cmd: sel("URLSession:dataTask:didReceiveResponse:completionHandler:"),
					Fn: func(_ objc.ID, _ objc.SEL, _, task, response, handler objc.ID) {
						const cancel, allow = 0, 1 // NSURLSessionResponseDisposition
						t := httpTaskOf(task)
						if t == nil {
							CallBlock(handler, cancel)
							return
						}
						if t.resp == nil {
							t.resp = parseHTTPResponse(response)
						}
						if t.redirectStopped || (t.noRedirect && imageload.IsRedirectStatus(t.resp.Status)) {
							t.redirectStopped = true
							CallBlock(handler, cancel)
							return
						}
						if t.dst != "" && (t.resp.Status == 200 || t.resp.Status == 206) {
							f, err := os.OpenFile(t.dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
							if err != nil {
								t.writeErr = err
								CallBlock(handler, cancel)
								return
							}
							t.file = f
							CallBlock(handler, allow)
							return
						}
						if exp := int64(ffi.GetInt(response, sel("expectedContentLength"))); exp > 0 {
							initCap := min(exp, maxAppleInitCap, t.limit)
							t.body = make([]byte, 0, int(initCap))
						}
						CallBlock(handler, allow)
					}},
				{Cmd: sel("URLSession:dataTask:didReceiveData:"),
					Fn: func(_ objc.ID, _ objc.SEL, _, task, data objc.ID) {
						t := httpTaskOf(task)
						if t == nil || t.tooLarge || t.redirectStopped || t.writeErr != nil || data == 0 {
							return
						}
						if t.file != nil {
							if _, err := t.file.Write(Bytes(data)); err != nil {
								t.writeErr = err
								ffi.Send(task, sel("cancel"))
							}
							return
						}
						chunkLen := int64(ffi.GetUint(data, sel("length")))
						if chunkLen == 0 {
							return
						}
						if int64(len(t.body))+chunkLen > t.limit {
							t.tooLarge = true
							t.body = nil
							ffi.Send(task, sel("cancel"))
							return
						}
						t.body = append(t.body, Bytes(data)...)
					}},
				{Cmd: sel("URLSession:task:didCompleteWithError:"),
					Fn: func(_ objc.ID, _ objc.SEL, _, task, failure objc.ID) {
						httpTasks.Lock()
						t := httpTasks.byTask[task]
						delete(httpTasks.byTask, task)
						httpTasks.Unlock()
						if t == nil {
							return
						}
						if t.file != nil {
							if err := t.file.Close(); err != nil && t.writeErr == nil {
								t.writeErr = err
							}
						}
						switch {
						case t.writeErr != nil:
							t.done <- httpResult{resp: t.resp, err: fmt.Errorf("apple: writing %s: %w", t.dst, t.writeErr)}
						case t.tooLarge:
							t.done <- httpResult{err: fmt.Errorf("%w (limit %d bytes)", imageload.ErrResponseTooLarge, t.limit)}
						case t.redirectStopped:
							t.done <- httpResult{resp: t.resp, skippedBody: true}
						case failure != 0:
							t.done <- httpResult{err: errors.New("apple: " + GoString(ffi.GetID(failure, sel("localizedDescription"))))}
						default:
							if t.resp == nil {
								t.resp = &imageload.Response{Header: imageload.Header{}}
							}
							t.resp.Body = t.body
							t.done <- httpResult{resp: t.resp}
						}
					}},
			})
		urlSession.delegate = ffi.GetID(objc.ID(class), sel("new"))
		withPool(func() {
			config := ffi.GetID(objc.ID(Class("NSURLSessionConfiguration")), sel("ephemeralSessionConfiguration"))
			ffi.SendID(config, sel("setURLCache:"), objc.ID(0))
			ffi.SendUint(config, sel("setRequestCachePolicy:"), uint(1)) // NSURLRequestReloadIgnoringLocalCacheData
			ffi.SendID(config, sel("setHTTPCookieStorage:"), objc.ID(0))
			ffi.SendBool(config, sel("setHTTPShouldSetCookies:"), false)
			ffi.SendFloat(config, sel("setTimeoutIntervalForRequest:"), float64(imageload.HTTPReadTimeout.Seconds()))
			ffi.SendFloat(config, sel("setTimeoutIntervalForResource:"), float64(imageload.HTTPResourceTimeout.Seconds()))
			urlSession.id = ffi.GetID(ffi.GetIDOfIDIDID(objc.ID(Class("NSURLSession")), sel("sessionWithConfiguration:delegate:delegateQueue:"), config, urlSession.delegate, objc.ID(0)), sel("retain"))
			fileSession.Do(func() {
				// The same configuration, but a fetch to a file is bounded only by URLSession's default week, as updatedownload stops one that stalls.
				config := ffi.GetID(objc.ID(Class("NSURLSessionConfiguration")), sel("ephemeralSessionConfiguration"))
				ffi.SendID(config, sel("setURLCache:"), objc.ID(0))
				ffi.SendUint(config, sel("setRequestCachePolicy:"), uint(1))
				ffi.SendID(config, sel("setHTTPCookieStorage:"), objc.ID(0))
				ffi.SendBool(config, sel("setHTTPShouldSetCookies:"), false)
				ffi.SendFloat(config, sel("setTimeoutIntervalForRequest:"), float64(imageload.HTTPReadTimeout.Seconds()))
				fileSession.id = ffi.GetID(ffi.GetIDOfIDIDID(objc.ID(Class("NSURLSession")), sel("sessionWithConfiguration:delegate:delegateQueue:"), config, urlSession.delegate, objc.ID(0)), sel("retain"))
			})
		})
	})
	return urlSession.id
}

type httpResult struct {
	resp        *imageload.Response
	err         error
	skippedBody bool
}

// httpGet is imageload.HTTP: a data task, whose progress it reads every
// 100 ms, cancelled with ctx.
func httpGet(ctx context.Context, url string, header imageload.Header, progress imageload.Progress) (*imageload.Response, error) {
	return httpGetWith(ctx, url, header, progress, false)
}

// httpGetNoRedirect is imageload.HTTPNoRedirect: returns 3xx responses without
// following redirects or buffering redirect bodies.
func httpGetNoRedirect(ctx context.Context, url string, header imageload.Header, progress imageload.Progress) (*imageload.Response, error) {
	return httpGetWith(ctx, url, header, progress, true)
}

// httpGetToFile is imageload.HTTPToFile: httpGet, streaming a 200 or 206 response's body to dst rather than memory, without the buffered fetches' size and duration limits; any other response's body is read as httpGet reads it.
func httpGetToFile(ctx context.Context, url string, header imageload.Header, dst string, progress imageload.Progress) (*imageload.Response, error) {
	return httpGetTo(ctx, url, header, progress, false, dst)
}

// httpGetToFileNoRedirect is imageload.HTTPToFileNoRedirect: httpGetToFile, returning 3xx responses without following them.
func httpGetToFileNoRedirect(ctx context.Context, url string, header imageload.Header, dst string, progress imageload.Progress) (*imageload.Response, error) {
	return httpGetTo(ctx, url, header, progress, true, dst)
}

func httpGetWith(ctx context.Context, url string, header imageload.Header, progress imageload.Progress, noRedirect bool) (*imageload.Response, error) {
	return httpGetTo(ctx, url, header, progress, noRedirect, "")
}

func httpGetTo(ctx context.Context, url string, header imageload.Header, progress imageload.Progress, noRedirect bool, dst string) (*imageload.Response, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	sess := session()
	if dst != "" {
		sess = fileSession.id
	}
	t := &httpTask{
		done:       make(chan httpResult, 1),
		noRedirect: noRedirect,
		limit:      imageload.DownloadLimit(),
		dst:        dst,
	}
	var task objc.ID
	withPool(func() {
		u := ffi.GetIDOfID(objc.ID(Class("NSURL")), sel("URLWithString:"), NSString(url))
		if u == 0 {
			return
		}
		req := ffi.GetIDOfID(objc.ID(Class("NSMutableURLRequest")), sel("requestWithURL:"), u)
		for k, vs := range header {
			for _, v := range vs {
				ffi.SendIDID(req, sel("addValue:forHTTPHeaderField:"), NSString(v), NSString(k))
			}
		}
		task = ffi.GetID(ffi.GetIDOfID(sess, sel("dataTaskWithRequest:"), req), sel("retain"))
		if task == 0 {
			return
		}
		httpTasks.Lock()
		httpTasks.byTask[task] = t
		httpTasks.Unlock()
		ffi.Send(task, sel("resume"))
	})
	if task == 0 {
		return nil, errors.New("apple: not a URL: " + url)
	}
	defer ffi.Send(task, sel("release"))
	var tick <-chan time.Time
	if progress != nil {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		tick = ticker.C
	}
	for {
		select {
		case r := <-t.done:
			if r.err == nil && progress != nil && !r.skippedBody {
				if n := int64(ffi.GetInt(task, sel("countOfBytesReceived"))); dst != "" && n > 0 {
					progress(n, expected(task))
				} else {
					progress(int64(len(r.resp.Body)), expected(task))
				}
			}
			return r.resp, r.err
		case <-ctx.Done():
			ffi.Send(task, sel("cancel"))
			<-t.done
			return nil, ctx.Err()
		case <-tick:
			if n := int64(ffi.GetInt(task, sel("countOfBytesReceived"))); n > 0 {
				progress(n, expected(task))
			}
		}
	}
}

// expected is the bytes task expects, 0 when unknown.
func expected(task objc.ID) int64 {
	return max(int64(ffi.GetInt(task, sel("countOfBytesExpectedToReceive"))), 0)
}
