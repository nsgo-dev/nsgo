package driver

import (
	"cmp"
	"errors"
	"slices"
	"sync"
)

// DownloadCommand is a process-wide request for the background transfer host.
type DownloadCommand struct {
	Op, ID, URL, Path, CertificatePEM string
	Headers                           map[string]string
}

// DownloadProgress describes a durable transfer or an update to one running now.
type DownloadProgress struct {
	ID, Path, State, Error string
	Loaded, Total          int64
}

type knownDownload struct {
	progress DownloadProgress
	seq      uint64
}

type downloadSub struct {
	mu         sync.Mutex
	stopped    bool
	taskID     string
	schedule   func(func())
	deliver    func(DownloadProgress)
	lastSeq    uint64
	lastProg   DownloadProgress
	hasLast    bool
	lastByTask map[string]knownDownload
	queue      []DownloadProgress
}

func (s *downloadSub) push(progress DownloadProgress, seq uint64) {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	if s.taskID != "" {
		if seq <= s.lastSeq || (s.hasLast && s.lastProg == progress) {
			s.mu.Unlock()
			return
		}
		s.lastSeq = seq
		s.lastProg = progress
		s.hasLast = true
	} else {
		if prev, ok := s.lastByTask[progress.ID]; ok && (seq <= prev.seq || prev.progress == progress) {
			s.mu.Unlock()
			return
		}
		if s.lastByTask == nil {
			s.lastByTask = make(map[string]knownDownload)
		}
		s.lastByTask[progress.ID] = knownDownload{progress: progress, seq: seq}
	}
	s.queue = append(s.queue, progress)
	schedule := s.schedule
	s.mu.Unlock()
	schedule(s.drain)
}

func (s *downloadSub) drain() {
	s.mu.Lock()
	if s.stopped || len(s.queue) == 0 {
		s.mu.Unlock()
		return
	}
	progress := s.queue[0]
	s.queue[0] = DownloadProgress{}
	s.queue = s.queue[1:]
	if len(s.queue) == 0 {
		s.queue = nil
	}
	deliver := s.deliver
	s.mu.Unlock()
	deliver(progress)
}

func (s *downloadSub) forget(taskID string) {
	s.mu.Lock()
	if !s.stopped {
		if s.taskID != "" {
			if s.taskID == taskID {
				s.hasLast = false
				s.lastProg = DownloadProgress{}
			}
		} else {
			delete(s.lastByTask, taskID)
		}
	}
	s.mu.Unlock()
}

func (s *downloadSub) stop() {
	s.mu.Lock()
	s.stopped = true
	clear(s.queue)
	s.queue = nil
	s.lastByTask = nil
	s.mu.Unlock()
}

func downloadTerminal(state string) bool {
	switch state {
	case "completed", "failed", "canceled", "interrupted":
		return true
	}
	return false
}

var downloads struct {
	sync.Mutex
	send   func(DownloadCommand) error
	gen    uint64
	listed bool
	next   uint64
	seq    uint64
	known  map[string]knownDownload
	raw    map[uint64]func(DownloadProgress)
	global map[uint64]*downloadSub
	byTask map[string]map[uint64]*downloadSub
}

// ConnectDownloads installs the process's platform download host.
func ConnectDownloads(send func(DownloadCommand) error) {
	downloads.Lock()
	downloads.send = send
	downloads.gen++
	downloads.listed = false
	downloads.known = nil
	downloads.Unlock()
}

// ErrDownloadUnavailable is the reply on a platform without a download host.
var ErrDownloadUnavailable = errors.New("background downloads are unavailable")

// SendDownload forwards a command when the platform has a download host.
func SendDownload(command DownloadCommand) error {
	downloads.Lock()
	send := downloads.send
	gen := downloads.gen
	downloads.Unlock()
	if send == nil {
		return ErrDownloadUnavailable
	}
	err := send(command)
	if err != nil {
		return err
	}
	switch command.Op {
	case "list":
		downloads.Lock()
		if downloads.gen == gen {
			downloads.listed = true
		}
		downloads.Unlock()
	case "forget":
		var subs []*downloadSub
		downloads.Lock()
		if downloads.gen == gen {
			if entry, ok := downloads.known[command.ID]; ok && downloadTerminal(entry.progress.State) {
				delete(downloads.known, command.ID)
				if n := len(downloads.global) + len(downloads.byTask[command.ID]); n > 0 {
					subs = make([]*downloadSub, 0, n)
					for _, sub := range downloads.global {
						subs = append(subs, sub)
					}
					for _, sub := range downloads.byTask[command.ID] {
						subs = append(subs, sub)
					}
				}
			}
		}
		downloads.Unlock()
		for _, sub := range subs {
			sub.forget(command.ID)
		}
	}
	return nil
}

// HearDownloads registers a raw listener of the host's reports. The callback runs on the host's receiver and must return promptly.
func HearDownloads(fn func(DownloadProgress)) func() {
	downloads.Lock()
	defer downloads.Unlock()
	downloads.next++
	id := downloads.next
	if downloads.raw == nil {
		downloads.raw = make(map[uint64]func(DownloadProgress))
	}
	downloads.raw[id] = fn
	return func() {
		downloads.Lock()
		delete(downloads.raw, id)
		downloads.Unlock()
	}
}

// SubscribeDownloads registers a task-routed, deduplicated listener on the
// download host. An empty taskID receives every task; a non-empty taskID
// receives only reports with that ID. Known matching tasks are replayed only
// to this subscriber, and a "list" command is sent once per connected host.
// schedule posts drain onto the subscriber's goroutine; deliver runs inside drain.
func SubscribeDownloads(taskID string, schedule func(drain func()), deliver func(DownloadProgress)) (func(), error) {
	downloads.Lock()
	send := downloads.send
	if send == nil {
		downloads.Unlock()
		return nil, ErrDownloadUnavailable
	}
	gen := downloads.gen
	downloads.next++
	id := downloads.next
	sub := &downloadSub{
		taskID:   taskID,
		schedule: schedule,
		deliver:  deliver,
	}
	if taskID == "" {
		if downloads.global == nil {
			downloads.global = make(map[uint64]*downloadSub)
		}
		downloads.global[id] = sub
	} else {
		if downloads.byTask == nil {
			downloads.byTask = make(map[string]map[uint64]*downloadSub)
		}
		group := downloads.byTask[taskID]
		if group == nil {
			group = make(map[uint64]*downloadSub)
			downloads.byTask[taskID] = group
		}
		group[id] = sub
	}
	var replay []knownDownload
	if taskID == "" {
		if len(downloads.known) > 0 {
			replay = make([]knownDownload, 0, len(downloads.known))
			for _, entry := range downloads.known {
				replay = append(replay, entry)
			}
			slices.SortFunc(replay, func(a, b knownDownload) int {
				return cmp.Compare(a.seq, b.seq)
			})
		}
	} else if entry, ok := downloads.known[taskID]; ok {
		replay = []knownDownload{entry}
	}
	needList := !downloads.listed
	if needList {
		downloads.listed = true
	}
	downloads.Unlock()

	var stopOnce sync.Once
	stop := func() {
		stopOnce.Do(func() {
			sub.stop()
			downloads.Lock()
			if taskID == "" {
				delete(downloads.global, id)
			} else if group := downloads.byTask[taskID]; group != nil {
				delete(group, id)
				if len(group) == 0 {
					delete(downloads.byTask, taskID)
				}
			}
			downloads.Unlock()
		})
	}

	if needList {
		if err := send(DownloadCommand{Op: "list"}); err != nil {
			downloads.Lock()
			if downloads.gen == gen {
				downloads.listed = false
			}
			downloads.Unlock()
			stop()
			return nil, err
		}
	}

	for _, entry := range replay {
		sub.push(entry.progress, entry.seq)
	}

	return stop, nil
}

// ReportDownload delivers a change or a snapshot requested by Go.
func ReportDownload(progress DownloadProgress) {
	downloads.Lock()
	downloads.seq++
	seq := downloads.seq
	if progress.ID != "" {
		if downloads.known == nil {
			downloads.known = make(map[string]knownDownload)
		}
		downloads.known[progress.ID] = knownDownload{progress: progress, seq: seq}
	}
	var raw []func(DownloadProgress)
	if len(downloads.raw) > 0 {
		raw = make([]func(DownloadProgress), 0, len(downloads.raw))
		for _, fn := range downloads.raw {
			raw = append(raw, fn)
		}
	}
	var oneSub *downloadSub
	var subs []*downloadSub
	if n := len(downloads.global) + len(downloads.byTask[progress.ID]); n == 1 {
		for _, sub := range downloads.global {
			oneSub = sub
		}
		for _, sub := range downloads.byTask[progress.ID] {
			oneSub = sub
		}
	} else if n > 1 {
		subs = make([]*downloadSub, 0, n)
		for _, sub := range downloads.global {
			subs = append(subs, sub)
		}
		for _, sub := range downloads.byTask[progress.ID] {
			subs = append(subs, sub)
		}
	}
	downloads.Unlock()
	for _, fn := range raw {
		fn(progress)
	}
	if oneSub != nil {
		oneSub.push(progress, seq)
		return
	}
	for _, sub := range subs {
		sub.push(progress, seq)
	}
}
