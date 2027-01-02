// Package bgdownload implements the in-process background download host shared
// by desktop backends (Windows and Linux). Transfers stream to a staged partial
// file beside their destination, publish atomically on completion, support
// pause and HTTP Range/If-Range resume, exact leaf TLS certificate pinning,
// cancellation with cleanup, and durable JSON journal records across restarts.
//
// HTTP I/O is supplied by each backend's native Transport (WinHTTP on Windows,
// libsoup 3 on Linux) so minimal apps never link Go's net/http, crypto/tls or
// crypto/x509 stacks and downloads inherit the OS proxy and trust settings.
package bgdownload

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	defaultMaxParallel      = 4
	defaultProgressInterval = 250 * time.Millisecond
	copyBufferSize          = 64 << 10
	maxRedirects            = 10
)

// Request describes one HTTP GET hop executed by a backend Transport without
// following redirects.
type Request struct {
	URL            string
	Headers        map[string]string
	CertificatePEM string
}

// Response carries the status and headers of one HTTP response whose body is
// streamed to the consume callback passed to Transport.
type Response struct {
	Status        int
	Headers       map[string][]string
	ContentLength int64 // -1 when unknown
}

// Header returns the first value for key (matched canonically), or "".
func (r Response) Header(key string) string {
	if vs := r.Headers[driver.CanonicalHeaderKey(key)]; len(vs) > 0 {
		return vs[0]
	}
	return ""
}

// Transport executes one HTTP GET hop without following redirects, handing the
// response metadata and streaming body reader to consume.
type Transport func(ctx context.Context, req Request, consume func(resp Response, body io.Reader) error) error

// SafeError wraps an error message safe to surface and persist in download
// journals without leaking URLs, query parameters, or request headers.
type SafeError string

func (e SafeError) Error() string { return string(e) }

var (
	activeMu  sync.Mutex
	activeDir string
	activeMgr *Manager
)

// Configure connects the process-wide background download host rooted at the
// first non-empty data directory in dirs (storing its journal under
// <dataDir>/nsgo-downloads). Calling Configure again with the same directory is
// a no-op; calling it with a new directory cleanly replaces the prior manager.
func Configure(transport Transport, dirs ...string) {
	if transport == nil {
		return
	}
	var dataDir string
	for _, d := range dirs {
		if d != "" {
			dataDir = d
			break
		}
	}
	if dataDir == "" {
		return
	}
	journalDir := filepath.Join(dataDir, "nsgo-downloads")
	activeMu.Lock()
	if activeMgr != nil && activeDir == journalDir {
		activeMu.Unlock()
		return
	}
	prev := activeMgr
	activeMgr = nil
	activeDir = ""
	if prev != nil {
		prev.Close()
	}

	mgr, err := NewManager(journalDir, transport, nil)
	if err != nil {
		activeMu.Unlock()
		return
	}
	activeMgr = mgr
	activeDir = journalDir
	driver.ConnectDownloads(func(cmd driver.DownloadCommand) error {
		cmd.Headers = maps.Clone(cmd.Headers)
		mgr.Command(cmd)
		return nil
	})
	activeMu.Unlock()
}

// ResetForTest disconnects and closes the active process-wide manager, if any.
func ResetForTest() {
	activeMu.Lock()
	prev := activeMgr
	activeMgr = nil
	activeDir = ""
	driver.ConnectDownloads(nil)
	activeMu.Unlock()
	if prev != nil {
		prev.Close()
	}
}

// Manager owns in-process background download tasks and their durable journal.
type Manager struct {
	directory        string
	transport        Transport
	report           func(driver.DownloadProgress)
	progressInterval time.Duration
	maxParallel      int

	mu             sync.Mutex
	tasks          map[string]*task
	nextSeq        uint64
	running        int
	closed         bool
	reporting      bool
	pendingReports []driver.DownloadProgress
	wg             sync.WaitGroup
}

type taskRecord struct {
	ID        string                  `json:"ID"`
	Path      string                  `json:"Path"`
	State     string                  `json:"State"`
	Error     string                  `json:"Error,omitempty"`
	Loaded    int64                   `json:"Loaded"`
	Total     int64                   `json:"Total"`
	Validator string                  `json:"Validator,omitempty"`
	Request   *driver.DownloadCommand `json:"Request,omitempty"`
	Seq       uint64                  `json:"Seq,omitempty"`
}

type task struct {
	taskRecord
	partial  string
	stopping string
	cancel   context.CancelFunc
}

type attempt struct {
	id        string
	url       string
	headers   map[string]string
	certPEM   string
	partial   string
	validator string
}

// NewManager opens or creates a download journal in journalDir, reconciles any
// tasks left by a previous process, and prepares the manager for commands.
// When report is nil, updates are delivered to driver.ReportDownload.
func NewManager(journalDir string, transport Transport, report func(driver.DownloadProgress)) (*Manager, error) {
	if journalDir == "" {
		return nil, errors.New("download journal directory is required")
	}
	if transport == nil {
		return nil, errors.New("download transport is required")
	}
	if err := os.MkdirAll(journalDir, 0o700); err != nil {
		return nil, err
	}
	if report == nil {
		report = driver.ReportDownload
	}
	m := &Manager{
		directory:        journalDir,
		transport:        transport,
		report:           report,
		progressInterval: defaultProgressInterval,
		maxParallel:      defaultMaxParallel,
		tasks:            make(map[string]*task),
	}
	if err := m.restore(); err != nil {
		return nil, err
	}
	return m, nil
}

// Close cancels active HTTP attempts and waits for worker goroutines to exit
// without overwriting in-flight journal records, so a subsequent process
// reconciles interrupted transfers and preserves paused and terminal records.
func (m *Manager) Close() {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	m.closed = true
	var cancels []context.CancelFunc
	for _, t := range m.tasks {
		if t.cancel != nil {
			cancels = append(cancels, t.cancel)
		}
	}
	m.mu.Unlock()

	for _, cancel := range cancels {
		cancel()
	}
	m.wg.Wait()
}

// Command handles a process-wide download command.
func (m *Manager) Command(cmd driver.DownloadCommand) {
	var drain func()
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	switch cmd.Op {
	case "list":
		for _, t := range m.sortedTasksLocked() {
			if d := m.enqueueReportLocked(t.progress()); d != nil {
				drain = d
			}
		}
	case "start":
		if validID(cmd.ID) {
			drain = m.startLocked(cmd)
		}
	case "pause":
		if validID(cmd.ID) {
			drain = m.pauseLocked(cmd.ID)
		}
	case "resume":
		if validID(cmd.ID) {
			drain = m.resumeLocked(cmd.ID)
		}
	case "cancel":
		if validID(cmd.ID) {
			drain = m.cancelLocked(cmd.ID)
		}
	case "forget":
		if validID(cmd.ID) {
			m.forgetLocked(cmd.ID)
		}
	}
	m.mu.Unlock()
	if drain != nil {
		drain()
	}
}

func (m *Manager) startLocked(cmd driver.DownloadCommand) func() {
	if existing := m.tasks[cmd.ID]; existing != nil {
		return m.enqueueReportLocked(existing.progress())
	}
	dest := filepath.Clean(cmd.Path)
	m.nextSeq++
	reqCopy := cmd
	reqCopy.Path = dest
	reqCopy.Headers = maps.Clone(cmd.Headers)
	t := &task{
		ID:      cmd.ID,
		Path:    dest,
		State:   "queued",
		Total:   -1,
		Request: &reqCopy,
		Seq:     m.nextSeq,
		partial: partialPathFor(dest, cmd.ID),
	}

	if err := m.validateStartLocked(t); err != nil {
		m.tasks[cmd.ID] = t
		return m.failLocked(t, err.Error())
	}

	m.tasks[cmd.ID] = t
	if err := m.saveLocked(t); err != nil {
		t.State = "failed"
		t.Error = "cannot save the download request"
		t.scrubCredentials()
		return m.enqueueReportLocked(t.progress())
	}
	drain := m.enqueueReportLocked(t.progress())
	if d := m.pumpLocked(); d != nil && drain == nil {
		drain = d
	}
	return drain
}

func (m *Manager) validateStartLocked(t *task) error {
	if !filepath.IsAbs(t.Path) || strings.ContainsRune(t.Path, 0) || filepath.Dir(t.Path) == t.Path {
		return errors.New("download destination needs an absolute file path")
	}
	parent := filepath.Dir(t.Path)
	if info, err := os.Stat(parent); err != nil || !info.IsDir() {
		return errors.New("the destination needs an existing parent directory")
	}
	if info, err := os.Stat(t.Path); err == nil && info.IsDir() {
		return errors.New("the destination path is a directory")
	}
	if _, err := os.Stat(t.partial); err == nil {
		return errors.New("the partial download path is already in use")
	}
	for _, other := range m.tasks {
		if !isTerminal(other.State) && sameDestination(other.Path, t.Path) {
			return errors.New("a download already uses that destination")
		}
	}
	return validateRequest(*t.Request)
}

func (m *Manager) pauseLocked(id string) func() {
	t := m.tasks[id]
	if t == nil || isTerminal(t.State) || t.State == "publishing" || t.State == "paused" {
		return nil
	}
	if t.State == "queued" {
		t.State = "paused"
		t.Error = ""
		_ = m.saveLocked(t)
		drain := m.enqueueReportLocked(t.progress())
		if d := m.pumpLocked(); d != nil && drain == nil {
			drain = d
		}
		return drain
	}
	if t.State == "running" && t.stopping == "" {
		t.stopping = "paused"
		if t.cancel != nil {
			t.cancel()
		}
	}
	return nil
}

func (m *Manager) resumeLocked(id string) func() {
	t := m.tasks[id]
	if t == nil || t.State != "paused" || t.stopping != "" {
		return nil
	}
	if t.Request == nil || t.Request.URL == "" {
		return m.failLocked(t, "cannot resume download without request metadata")
	}
	t.State = "queued"
	t.Error = ""
	if err := m.saveLocked(t); err != nil {
		return m.failLocked(t, "cannot save the resumed download")
	}
	drain := m.enqueueReportLocked(t.progress())
	if d := m.pumpLocked(); d != nil && drain == nil {
		drain = d
	}
	return drain
}

func (m *Manager) cancelLocked(id string) func() {
	t := m.tasks[id]
	if t == nil || isTerminal(t.State) || t.State == "publishing" {
		return nil
	}
	if t.State == "running" {
		t.stopping = "canceled"
		if t.cancel != nil {
			t.cancel()
		}
		return nil
	}
	_ = os.Remove(t.partial)
	t.scrubCredentials()
	t.State = "canceled"
	t.Error = ""
	_ = m.saveLocked(t)
	drain := m.enqueueReportLocked(t.progress())
	if d := m.pumpLocked(); d != nil && drain == nil {
		drain = d
	}
	return drain
}

func (m *Manager) forgetLocked(id string) {
	t := m.tasks[id]
	if t == nil || !isTerminal(t.State) {
		return
	}
	if err := os.Remove(m.recordPath(id)); err == nil || os.IsNotExist(err) {
		_ = os.Remove(t.partial)
		delete(m.tasks, id)
	}
}

func (m *Manager) failLocked(t *task, message string) func() {
	_ = os.Remove(t.partial)
	t.scrubCredentials()
	t.State = "failed"
	t.Error = message
	_ = m.saveLocked(t)
	return m.enqueueReportLocked(t.progress())
}

func (m *Manager) pumpLocked() func() {
	if m.closed {
		return nil
	}
	var drain func()
	for _, t := range m.sortedTasksLocked() {
		if m.running >= m.maxParallel {
			break
		}
		if t.State != "queued" {
			continue
		}
		if t.Request == nil {
			if d := m.failLocked(t, "missing download request"); d != nil && drain == nil {
				drain = d
			}
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		t.cancel = cancel
		t.stopping = ""
		t.State = "running"
		t.Error = ""
		if err := m.saveLocked(t); err != nil {
			cancel()
			t.cancel = nil
			if d := m.failLocked(t, "cannot save the download state"); d != nil && drain == nil {
				drain = d
			}
			continue
		}
		if d := m.enqueueReportLocked(t.progress()); d != nil && drain == nil {
			drain = d
		}
		att := attempt{
			id:        t.ID,
			url:       t.Request.URL,
			headers:   maps.Clone(t.Request.Headers),
			certPEM:   t.Request.CertificatePEM,
			partial:   t.partial,
			validator: t.Validator,
		}
		m.running++
		m.wg.Add(1)
		go m.runWorker(ctx, t, att)
	}
	return drain
}

func (m *Manager) runWorker(ctx context.Context, t *task, att attempt) {
	defer m.wg.Done()
	newValidator, transferErr := m.transfer(ctx, att, func(loaded, total int64, validator string) {
		var drain func()
		m.mu.Lock()
		if !m.closed && t.State == "running" && t.stopping == "" {
			t.Loaded = loaded
			t.Total = total
			if validator != t.Validator {
				t.Validator = validator
				_ = m.saveLocked(t)
			}
			drain = m.enqueueReportLocked(t.progress())
		}
		m.mu.Unlock()
		if drain != nil {
			drain()
		}
	})

	var drain func()
	m.mu.Lock()
	m.running--
	if t.cancel != nil {
		t.cancel()
		t.cancel = nil
	}
	if m.closed {
		m.mu.Unlock()
		return
	}
	t.Validator = newValidator
	stopping := t.stopping
	t.stopping = ""

	switch {
	case stopping == "paused":
		if info, err := os.Stat(t.partial); err == nil {
			t.Loaded = info.Size()
		} else {
			t.Loaded = 0
			t.Validator = ""
		}
		t.State = "paused"
		t.Error = ""
		_ = m.saveLocked(t)
		drain = m.enqueueReportLocked(t.progress())
	case stopping == "canceled":
		_ = os.Remove(t.partial)
		t.scrubCredentials()
		t.State = "canceled"
		t.Error = ""
		_ = m.saveLocked(t)
		drain = m.enqueueReportLocked(t.progress())
	case transferErr != nil:
		drain = m.failLocked(t, transferErr.Error())
	default:
		if info, err := os.Stat(t.partial); err != nil {
			drain = m.failLocked(t, "cannot publish the downloaded file")
		} else {
			t.Loaded = info.Size()
			t.Total = info.Size()
			t.State = "publishing"
			if err := m.saveLocked(t); err != nil {
				drain = m.failLocked(t, "cannot save the downloaded file's state")
			} else if err := os.Rename(t.partial, t.Path); err != nil {
				drain = m.failLocked(t, "cannot publish the downloaded file")
			} else {
				t.scrubCredentials()
				t.State = "completed"
				t.Error = ""
				_ = m.saveLocked(t)
				drain = m.enqueueReportLocked(t.progress())
			}
		}
	}
	if d := m.pumpLocked(); d != nil && drain == nil {
		drain = d
	}
	m.mu.Unlock()

	if drain != nil {
		drain()
	}
}

var errRetryFromZero = errors.New("retry from zero")

func (m *Manager) transfer(ctx context.Context, att attempt, onProgress func(loaded, total int64, validator string)) (string, error) {
	var offset int64
	validator := att.validator
	if validator != "" {
		if info, err := os.Stat(att.partial); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
			offset = info.Size()
		}
	}

	nextValidator, err := m.transferOnce(ctx, att, offset, validator, onProgress)
	if errors.Is(err, errRetryFromZero) && offset > 0 {
		return m.transferOnce(ctx, att, 0, "", onProgress)
	}
	return nextValidator, err
}

func (m *Manager) transferOnce(ctx context.Context, att attempt, offset int64, validator string, onProgress func(loaded, total int64, validator string)) (string, error) {
	curURL, err := url.Parse(att.url)
	if err != nil {
		return validator, errors.New("invalid download URL")
	}
	baseHeaders := maps.Clone(att.headers)

	for hop := 0; hop <= maxRedirects; hop++ {
		headers := maps.Clone(baseHeaders)
		if headers == nil {
			headers = make(map[string]string, 3)
		}
		headers["Accept-Encoding"] = "identity"
		if offset > 0 && validator != "" {
			headers["Range"] = fmt.Sprintf("bytes=%d-", offset)
			headers["If-Range"] = validator
		}

		var redirectTo *url.URL
		var nextValidator = validator
		req := Request{
			URL:            curURL.String(),
			Headers:        headers,
			CertificatePEM: att.certPEM,
		}

		callErr := m.transport(ctx, req, func(resp Response, body io.Reader) error {
			if isRedirect(resp.Status) {
				loc := strings.TrimSpace(resp.Header("Location"))
				if loc == "" {
					return SafeError(fmt.Sprintf("the server returned HTTP %d", resp.Status))
				}
				nextURL, parseErr := curURL.Parse(loc)
				if parseErr != nil || nextURL.Hostname() == "" || nextURL.User != nil ||
					(nextURL.Scheme != "http" && nextURL.Scheme != "https") {
					return SafeError("invalid redirect URL")
				}
				if att.certPEM != "" && nextURL.Scheme != "https" {
					return SafeError("a pinned download requires HTTPS")
				}
				redirectTo = nextURL
				return nil
			}

			if resp.Status == 416 && offset > 0 {
				return errRetryFromZero
			}

			var total int64
			effectiveOffset := offset
			switch {
			case resp.Status == 206 && offset > 0:
				rangeTotal, ok := parseContentRange(resp.Header("Content-Range"), offset, resp.ContentLength)
				if !ok {
					return SafeError("the server returned an invalid byte range")
				}
				if current := extractValidator(resp); current != "" && current != validator {
					return SafeError("the server's file changed during the download")
				}
				total = rangeTotal
			case resp.Status == 200:
				effectiveOffset = 0
				total = resp.ContentLength
				nextValidator = extractValidator(resp)
			default:
				return SafeError(fmt.Sprintf("the server returned HTTP %d", resp.Status))
			}

			if enc := resp.Header("Content-Encoding"); enc != "" && !strings.EqualFold(enc, "identity") {
				return SafeError("the server encoded a byte-range download")
			}

			return m.streamBody(ctx, att.partial, body, effectiveOffset, total, nextValidator, onProgress)
		})

		if callErr != nil {
			if errors.Is(callErr, errRetryFromZero) {
				return validator, errRetryFromZero
			}
			if ctx.Err() != nil {
				return nextValidator, nil
			}
			return nextValidator, sanitizeTransferError(callErr)
		}
		if redirectTo != nil {
			if hop == maxRedirects {
				return validator, errors.New("too many redirects")
			}
			if !sameOrigin(curURL, redirectTo) {
				stripSensitiveHeaders(baseHeaders)
			}
			curURL = redirectTo
			continue
		}
		return nextValidator, nil
	}
	return validator, errors.New("too many redirects")
}

func (m *Manager) streamBody(ctx context.Context, partialPath string, body io.Reader, offset, total int64, validator string, onProgress func(loaded, total int64, validator string)) error {
	loaded := offset
	onProgress(loaded, total, validator)
	if ctx.Err() != nil {
		return nil
	}

	var (
		file *os.File
		err  error
	)
	if offset == 0 {
		file, err = os.OpenFile(partialPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	} else {
		file, err = os.OpenFile(partialPath, os.O_CREATE|os.O_WRONLY, 0o600)
		if err == nil {
			if err = file.Truncate(offset); err == nil {
				_, err = file.Seek(offset, io.SeekStart)
			}
			if err != nil {
				_ = file.Close()
			}
		}
	}
	if err != nil {
		return SafeError("cannot open the partial download file")
	}

	buf := make([]byte, copyBufferSize)
	var lastReport time.Time
	var writeErr error
	for {
		n, readErr := body.Read(buf)
		if n > 0 {
			if total >= 0 && int64(n) > total-loaded {
				writeErr = SafeError("the response exceeded its advertised length")
				break
			}
			if _, err := file.Write(buf[:n]); err != nil {
				writeErr = SafeError("cannot write the downloaded file")
				break
			}
			loaded += int64(n)
			if now := time.Now(); lastReport.IsZero() || now.Sub(lastReport) >= m.progressInterval {
				onProgress(loaded, total, validator)
				lastReport = now
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			if ctx.Err() != nil {
				break
			}
			writeErr = sanitizeTransferError(readErr)
			break
		}
	}

	syncErr := file.Sync()
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if ctx.Err() != nil {
		return nil
	}
	if err := errors.Join(syncErr, closeErr); err != nil {
		return SafeError("cannot write the downloaded file")
	}
	if total >= 0 && loaded != total {
		return SafeError("the response ended before its advertised length")
	}
	onProgress(loaded, total, validator)
	return nil
}

func validateRequest(cmd driver.DownloadCommand) error {
	u, err := url.Parse(cmd.URL)
	if err != nil || u == nil || u.Hostname() == "" || u.User != nil ||
		(u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("invalid download URL")
	}
	for name, value := range cmd.Headers {
		switch strings.ToLower(name) {
		case "range", "if-range", "accept-encoding":
			return fmt.Errorf("download manages the %q header", name)
		}
		if strings.TrimSpace(name) != name || name == "" || strings.ContainsAny(name+value, "\r\n\x00") {
			return errors.New("invalid download header")
		}
	}
	if cmd.CertificatePEM != "" {
		if u.Scheme != "https" {
			return errors.New("a pinned download requires HTTPS")
		}
		block, _ := pem.Decode([]byte(cmd.CertificatePEM))
		if block == nil || block.Type != "CERTIFICATE" || len(block.Bytes) == 0 {
			return errors.New("the pinned certificate is invalid for the download host")
		}
	}
	return nil
}

func isRedirect(status int) bool {
	switch status {
	case 301, 302, 303, 307, 308:
		return true
	}
	return false
}

func sameOrigin(a, b *url.URL) bool {
	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host)
}

func stripSensitiveHeaders(headers map[string]string) {
	for k := range headers {
		switch strings.ToLower(k) {
		case "authorization", "proxy-authorization", "cookie":
			delete(headers, k)
		}
	}
}

func extractValidator(resp Response) string {
	etag := strings.TrimSpace(resp.Header("ETag"))
	// RFC 9110 §13.1.5: If-Range requires a strong ETag (starts with '"').
	if strings.HasPrefix(etag, `"`) {
		return etag
	}
	return strings.TrimSpace(resp.Header("Last-Modified"))
}

func parseContentRange(value string, offset, contentLength int64) (int64, bool) {
	rest, ok := strings.CutPrefix(strings.TrimSpace(value), "bytes ")
	if !ok {
		return 0, false
	}
	rangePart, totalPart, ok := strings.Cut(rest, "/")
	if !ok {
		return 0, false
	}
	startPart, endPart, ok := strings.Cut(rangePart, "-")
	if !ok {
		return 0, false
	}
	start, err1 := strconv.ParseInt(startPart, 10, 64)
	end, err2 := strconv.ParseInt(endPart, 10, 64)
	total, err3 := strconv.ParseInt(totalPart, 10, 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, false
	}
	if start != offset || start > end || end != total-1 {
		return 0, false
	}
	if contentLength >= 0 && contentLength != total-offset {
		return 0, false
	}
	return total, true
}

func sanitizeTransferError(err error) error {
	if err == nil {
		return nil
	}
	if safe, ok := errors.AsType[SafeError](err); ok {
		return errors.New(string(safe))
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("the download timed out")
	}
	return errors.New("the download failed")
}

func (m *Manager) enqueueReportLocked(p driver.DownloadProgress) func() {
	m.pendingReports = append(m.pendingReports, p)
	if m.reporting {
		return nil
	}
	m.reporting = true
	return m.drainReports
}

func (m *Manager) drainReports() {
	for {
		m.mu.Lock()
		if len(m.pendingReports) == 0 {
			m.reporting = false
			m.mu.Unlock()
			return
		}
		p := m.pendingReports[0]
		m.pendingReports[0] = driver.DownloadProgress{}
		m.pendingReports = m.pendingReports[1:]
		if len(m.pendingReports) == 0 {
			m.pendingReports = nil
		}
		fn := m.report
		m.mu.Unlock()
		fn(p)
	}
}

func (m *Manager) sortedTasksLocked() []*task {
	list := make([]*task, 0, len(m.tasks))
	for _, t := range m.tasks {
		list = append(list, t)
	}
	slices.SortFunc(list, func(a, b *task) int {
		if a.Seq != b.Seq {
			if a.Seq < b.Seq {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	return list
}

func (m *Manager) recordPath(id string) string {
	return filepath.Join(m.directory, id+".json")
}

func (m *Manager) saveLocked(t *task) error {
	data, err := json.Marshal(&t.taskRecord)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(m.directory, ".record-*")
	if err != nil {
		return err
	}
	tmpName := f.Name()
	defer os.Remove(tmpName)
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	return os.Rename(tmpName, m.recordPath(t.ID))
}

func (m *Manager) restore() error {
	entries, err := os.ReadDir(m.directory)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".record-") {
			_ = os.Remove(filepath.Join(m.directory, name))
			continue
		}
		id, ok := strings.CutSuffix(name, ".json")
		if !ok || !validID(id) {
			continue
		}
		data, err := os.ReadFile(m.recordPath(id))
		if err != nil {
			continue
		}
		var rec taskRecord
		if json.Unmarshal(data, &rec) != nil || rec.ID != id || !filepath.IsAbs(rec.Path) {
			continue
		}
		rec.Path = filepath.Clean(rec.Path)
		t := &task{
			taskRecord: rec,
			partial:    partialPathFor(rec.Path, id),
		}
		if t.Seq > m.nextSeq {
			m.nextSeq = t.Seq
		}
		switch t.State {
		case "completed", "failed", "canceled", "interrupted":
			_ = os.Remove(t.partial)
			if t.Request != nil {
				t.scrubCredentials()
				_ = m.saveLocked(t)
			}
		case "paused":
			if t.Request == nil || t.Request.URL == "" {
				_ = os.Remove(t.partial)
				t.scrubCredentials()
				t.State = "interrupted"
				t.Error = "the previous download process ended"
				_ = m.saveLocked(t)
			} else if info, err := os.Stat(t.partial); err == nil && info.Mode().IsRegular() {
				t.Loaded = info.Size()
			} else {
				t.Loaded = 0
				t.Validator = ""
			}
		case "publishing":
			if pInfo, err := os.Stat(t.partial); err == nil && pInfo.Size() == t.Loaded {
				if err := os.Rename(t.partial, t.Path); err == nil {
					t.scrubCredentials()
					t.State = "completed"
					t.Error = ""
					_ = m.saveLocked(t)
				} else {
					_ = os.Remove(t.partial)
					t.scrubCredentials()
					t.State = "interrupted"
					t.Error = "the previous download process ended"
					_ = m.saveLocked(t)
				}
			} else if dInfo, err := os.Stat(t.Path); err == nil && dInfo.Size() == t.Loaded {
				t.scrubCredentials()
				t.State = "completed"
				t.Error = ""
				_ = m.saveLocked(t)
			} else {
				_ = os.Remove(t.partial)
				t.scrubCredentials()
				t.State = "interrupted"
				t.Error = "the previous download process ended"
				_ = m.saveLocked(t)
			}
		default:
			// queued or running transfers belonged to a process that has ended.
			_ = os.Remove(t.partial)
			t.scrubCredentials()
			t.State = "interrupted"
			t.Error = "the previous download process ended"
			_ = m.saveLocked(t)
		}
		m.tasks[id] = t
	}
	return nil
}

func (t *task) progress() driver.DownloadProgress {
	state := t.State
	if state == "publishing" {
		state = "running"
	}
	return driver.DownloadProgress{
		ID:     t.ID,
		Path:   t.Path,
		State:  state,
		Loaded: t.Loaded,
		Total:  t.Total,
		Error:  t.Error,
	}
}

func (t *task) scrubCredentials() {
	t.Request = nil
	t.Validator = ""
}

func partialPathFor(destination, id string) string {
	return filepath.Join(filepath.Dir(destination), ".nsgo-download-"+id+".part")
}

func sameDestination(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func isTerminal(state string) bool {
	switch state {
	case "completed", "failed", "canceled", "interrupted":
		return true
	}
	return false
}

func validID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
