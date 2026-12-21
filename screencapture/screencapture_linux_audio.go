//go:build linux && !android && !nsgotui && !nsgoandroidhost

package screencapture

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"structs"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	linuxAudioSampleRate = 48000
	linuxAudioChannels   = 2
	pwAny                = ^uint32(0)
	pwAutoConnect        = 1
	pwMapBuffers         = 4
	pwDontReconnect      = 128
	pwClient             = "PipeWire:Interface:Client"
	pwNode               = "PipeWire:Interface:Node"
	pwPort               = "PipeWire:Interface:Port"
)

func decodeLinuxPCMF32LE(raw []byte, channels int) ([]float32, bool) {
	if channels <= 0 {
		return nil, false
	}
	frameBytes := channels * 4
	frames := len(raw) / frameBytes
	if frames <= 0 {
		return nil, false
	}
	total := frames * channels
	out := make([]float32, total)
	for i := range total {
		out[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
	}
	return out, true
}

func linuxPipeWireAudioFormatPOD(sampleRate, channels uint32) [21]uint64 {
	// Each word pairs two little-endian SPA fields, including padding.
	pair := func(lo, hi uint32) uint64 { return uint64(lo) | uint64(hi)<<32 }
	const (
		id         = 3
		integer    = 4
		array      = 13
		object     = 15
		format     = 0x40003
		enumFormat = 3
		f32LE      = 0x11b
		fl         = 3
		fr         = 4
	)
	return [21]uint64{
		pair(160, object), pair(format, enumFormat),
		1, pair(4, id), 1, // Audio
		2, pair(4, id), 1, // Raw
		0x10001, pair(4, id), f32LE,
		0x10003, pair(4, integer), uint64(sampleRate),
		0x10004, pair(4, integer), uint64(channels),
		0x10005, pair(16, array), pair(4, id), pair(fl, fr),
	}
}

type linuxPWPIDs struct{ app, sec string }
type linuxPWNode struct {
	class  string
	client uint32
	pids   linuxPWPIDs
}
type linuxPWPort struct {
	node, index        uint32
	direction, channel string
}
type linuxPWLink struct{ outputNode, outputPort, inputNode, inputPort uint32 }

type linuxPWGraph struct {
	self    string
	capture uint32
	clients map[uint32]linuxPWPIDs
	nodes   map[uint32]linuxPWNode
	ports   map[uint32]linuxPWPort
	links   map[linuxPWLink]uintptr
}

func newLinuxPWGraph(self string) *linuxPWGraph {
	return &linuxPWGraph{self: self, capture: pwAny, clients: make(map[uint32]linuxPWPIDs), nodes: make(map[uint32]linuxPWNode), ports: make(map[uint32]linuxPWPort), links: make(map[linuxPWLink]uintptr)}
}

func linuxPWID(s string) uint32 {
	n, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return pwAny
	}
	return uint32(n)
}

func (g *linuxPWGraph) add(id uint32, kind string, props map[string]string) {
	pids := linuxPWPIDs{props["application.process.id"], props["pipewire.sec.pid"]}
	switch kind {
	case pwClient:
		g.clients[id] = pids
	case pwNode:
		g.nodes[id] = linuxPWNode{props["media.class"], linuxPWID(props["client.id"]), pids}
	case pwPort:
		g.ports[id] = linuxPWPort{linuxPWID(props["node.id"]), linuxPWID(props["port.id"]), props["port.direction"], props["audio.channel"]}
	}
}

func (g *linuxPWGraph) remove(id uint32) {
	delete(g.clients, id)
	delete(g.nodes, id)
	delete(g.ports, id)
	if id == g.capture {
		g.capture = pwAny
	}
	for port, p := range g.ports {
		if p.node == id {
			delete(g.ports, port)
		}
	}
}

func (g *linuxPWGraph) eligible(id uint32) bool {
	n := g.nodes[id]
	if id == g.capture || n.class != "Stream/Output/Audio" {
		return false
	}
	c := g.clients[n.client]
	known := false
	for _, pid := range [...]string{n.pids.app, n.pids.sec, c.app, c.sec} {
		if pid == g.self {
			return false
		}
		if v := linuxPWID(pid); v != pwAny && v != 0 {
			known = true
		}
	}
	return known
}

func (p linuxPWPort) routesTo(input string) bool {
	if input != "FL" && input != "FR" {
		return false
	}
	switch p.channel {
	case "MONO", "FC":
		return true
	case "FL", "RL", "SL":
		return input == "FL"
	case "FR", "RR", "SR":
		return input == "FR"
	default:
		return (p.channel == "" || strings.HasPrefix(p.channel, "AUX")) && p.index != pwAny && (p.index%2 == 0) == (input == "FL")
	}
}

func (g *linuxPWGraph) reconcile(create func(linuxPWLink) uintptr, destroy func(uintptr)) {
	wanted := make(map[linuxPWLink]bool)
	for inID, in := range g.ports {
		if g.capture == pwAny || in.node != g.capture || in.direction != "in" {
			continue
		}
		for outID, out := range g.ports {
			if out.direction == "out" && out.routesTo(in.channel) && g.eligible(out.node) {
				wanted[linuxPWLink{out.node, outID, in.node, inID}] = true
			}
		}
	}
	for link, proxy := range g.links {
		if !wanted[link] {
			destroy(proxy)
			delete(g.links, link)
		}
	}
	for link := range wanted {
		if g.links[link] == 0 {
			if proxy := create(link); proxy != 0 {
				g.links[link] = proxy
			}
		}
	}
}

type linuxPWHook [6]uintptr
type linuxPWRegistryEvents struct {
	_              structs.HostLayout
	version        uint32
	_              uint32
	global, remove uintptr
}
type linuxPWStreamEvents struct {
	_                                                                                   structs.HostLayout
	version                                                                             uint32
	_                                                                                   uint32
	destroy, state, control, io, param, add, remove, process, drained, command, trigger uintptr
}
type linuxPWDict struct {
	_            structs.HostLayout
	flags, count uint32
	items        *linuxPWItem
}
type linuxPWItem struct {
	_          structs.HostLayout
	key, value uintptr
}
type linuxPWBuffer struct {
	_                     structs.HostLayout
	buffer                *linuxSPABuffer
	userData              uintptr
	size, requested, time uint64
}
type linuxSPABuffer struct {
	_                     structs.HostLayout
	metasCount, dataCount uint32
	metas                 uintptr
	data                  *linuxSPAData
}
type linuxSPAData struct {
	_                  structs.HostLayout
	typ, flags         uint32
	fd                 int64
	mapOffset, maxSize uint32
	data               *byte
	chunk              *linuxSPAChunk
}
type linuxSPAChunk struct {
	_             structs.HostLayout
	offset, size  uint32
	stride, flags int32
}

var linuxPW struct {
	once                           sync.Once
	ok                             bool
	global, remove, state, process uintptr
	init                           func(uintptr, uintptr)
	threadLoopNew                  func(string, uintptr) uintptr
	threadLoopGetLoop              func(uintptr) uintptr
	threadLoopStart                func(uintptr) int32
	threadLoopStop                 func(uintptr)
	threadLoopDestroy              func(uintptr)
	threadLoopLock                 func(uintptr)
	threadLoopUnlock               func(uintptr)
	contextNew                     func(uintptr, uintptr, uintptr) uintptr
	contextConnect                 func(uintptr, uintptr, uintptr) uintptr
	contextDestroy                 func(uintptr)
	coreGetRegistry                func(uintptr, uint32, uintptr) uintptr
	coreCreateObject               func(uintptr, string, string, uint32, uintptr, uintptr) uintptr
	coreDisconnect                 func(uintptr) int32
	registryAddListener            func(uintptr, *linuxPWHook, *linuxPWRegistryEvents, uintptr) int32
	proxyDestroy                   func(uintptr)
	propertiesNewString            func(string) uintptr
	propertiesSet                  func(uintptr, string, string) int32
	propertiesFree                 func(uintptr)
	streamNew                      func(uintptr, string, uintptr) uintptr
	streamAddListener              func(uintptr, *linuxPWHook, *linuxPWStreamEvents, uintptr)
	streamConnect                  func(uintptr, int32, uint32, uint32, **uint64, uint32) int32
	streamDisconnect               func(uintptr) int32
	streamDestroy                  func(uintptr)
	streamGetNodeId                func(uintptr) uint32
	streamDequeueBuffer            func(uintptr) *linuxPWBuffer
	streamQueueBuffer              func(uintptr, *linuxPWBuffer) int32
}

func loadLinuxAudioCapture() bool { return loadLinuxCapture() && loadLinuxPipeWire() }

func loadLinuxPipeWire() bool {
	p := &linuxPW
	p.once.Do(func() {
		if unsafe.Sizeof(uintptr(0)) != 8 || binary.NativeEndian.Uint16([]byte{1, 0}) != 1 {
			return
		}
		lib, err := linuxDlopenFirst("libpipewire-0.3.so.0", "libpipewire-0.3.so")
		if err != nil {
			return
		}
		if !linuxBindSymbols(lib, map[string]any{
			"pw_init":                  &p.init,
			"pw_thread_loop_new":       &p.threadLoopNew,
			"pw_thread_loop_get_loop":  &p.threadLoopGetLoop,
			"pw_thread_loop_start":     &p.threadLoopStart,
			"pw_thread_loop_stop":      &p.threadLoopStop,
			"pw_thread_loop_destroy":   &p.threadLoopDestroy,
			"pw_thread_loop_lock":      &p.threadLoopLock,
			"pw_thread_loop_unlock":    &p.threadLoopUnlock,
			"pw_context_new":           &p.contextNew,
			"pw_context_connect":       &p.contextConnect,
			"pw_context_destroy":       &p.contextDestroy,
			"pw_core_get_registry":     &p.coreGetRegistry,
			"pw_core_create_object":    &p.coreCreateObject,
			"pw_core_disconnect":       &p.coreDisconnect,
			"pw_registry_add_listener": &p.registryAddListener,
			"pw_proxy_destroy":         &p.proxyDestroy,
			"pw_properties_new_string": &p.propertiesNewString,
			"pw_properties_set":        &p.propertiesSet,
			"pw_properties_free":       &p.propertiesFree,
			"pw_stream_new":            &p.streamNew,
			"pw_stream_add_listener":   &p.streamAddListener,
			"pw_stream_connect":        &p.streamConnect,
			"pw_stream_disconnect":     &p.streamDisconnect,
			"pw_stream_destroy":        &p.streamDestroy,
			"pw_stream_get_node_id":    &p.streamGetNodeId,
			"pw_stream_dequeue_buffer": &p.streamDequeueBuffer,
			"pw_stream_queue_buffer":   &p.streamQueueBuffer,
		}) {
			purego.Dlclose(lib)
			return
		}
		p.global = purego.NewCallback(linuxPWGlobal)
		p.remove = purego.NewCallback(linuxPWRemove)
		p.state = purego.NewCallback(linuxPWState)
		p.process = purego.NewCallback(linuxPWProcess)
		p.init(0, 0)
		p.ok = true
	})
	return p.ok
}

var linuxPWSessions sync.Map
var linuxPWSeq atomic.Uintptr

type linuxPWSession struct {
	id, loop, context, core, registry, stream uintptr
	started                                   bool
	graph                                     *linuxPWGraph
	pin                                       runtime.Pinner
	frames                                    chan AudioFrame
	failed                                    chan struct{}
	first                                     time.Time
}

func linuxPWLookup(id uintptr) *linuxPWSession {
	v, _ := linuxPWSessions.Load(id)
	s, _ := v.(*linuxPWSession)
	return s
}

func linuxPWGlobal(data uintptr, id, _ uint32, typ uintptr, _ uint32, dict *linuxPWDict) {
	s := linuxPWLookup(data)
	if s == nil || dict == nil {
		return
	}
	kind := linuxGoStr(typ)
	if kind != pwClient && kind != pwNode && kind != pwPort {
		return
	}
	props := make(map[string]string)
	if dict.items != nil && dict.count > 0 {
		for _, item := range unsafe.Slice(dict.items, dict.count) {
			props[linuxGoStr(item.key)] = linuxGoStr(item.value)
		}
	}
	s.graph.add(id, kind, props)
	s.graph.reconcile(s.link, linuxPW.proxyDestroy)
}

func linuxPWRemove(data uintptr, id uint32) {
	if s := linuxPWLookup(data); s != nil {
		s.graph.remove(id)
		s.graph.reconcile(s.link, linuxPW.proxyDestroy)
	}
}

func linuxPWState(data uintptr, old, state int32, _ uintptr) {
	s := linuxPWLookup(data)
	if s == nil {
		return
	}
	if state < 0 || (old > 0 && state == 0) {
		select {
		case s.failed <- struct{}{}:
		default:
		}
		return
	}
	s.updateCapture()
}

func (s *linuxPWSession) updateCapture() {
	if s.graph != nil {
		s.graph.capture = linuxPW.streamGetNodeId(s.stream)
		s.graph.reconcile(s.link, linuxPW.proxyDestroy)
	}
}

func (s *linuxPWSession) link(l linuxPWLink) uintptr {
	props := linuxPW.propertiesNewString(fmt.Sprintf("link.output.node=%d link.output.port=%d link.input.node=%d link.input.port=%d object.linger=false", l.outputNode, l.outputPort, l.inputNode, l.inputPort))
	if props == 0 {
		return 0
	}
	defer linuxPW.propertiesFree(props)
	// pw_properties starts with the spa_dict expected by pw_core_create_object.
	return linuxPW.coreCreateObject(s.core, "link-factory", "PipeWire:Interface:Link", 3, props, 0)
}

func linuxPWSamples(b *linuxSPABuffer) ([]float32, bool) {
	if b == nil || b.dataCount == 0 || b.data == nil {
		return nil, false
	}
	d := b.data
	c := d.chunk
	const corruptedOrEmpty = 1 | 2
	if c == nil || c.flags&corruptedOrEmpty != 0 || d.data == nil || d.maxSize == 0 || c.size == 0 || c.size > d.maxSize {
		return nil, false
	}
	raw := unsafe.Slice(d.data, d.maxSize)
	offset := c.offset % d.maxSize
	if c.size <= d.maxSize-offset {
		return decodeLinuxPCMF32LE(raw[offset:offset+c.size], linuxAudioChannels)
	}
	// SPA offsets are modulo maxsize; a chunk may wrap around the mapping.
	joined := make([]byte, c.size)
	n := copy(joined, raw[offset:])
	copy(joined[n:], raw)
	return decodeLinuxPCMF32LE(joined, linuxAudioChannels)
}

func linuxPWProcess(data uintptr) {
	s := linuxPWLookup(data)
	if s == nil {
		return
	}
	b := linuxPW.streamDequeueBuffer(s.stream)
	if b == nil {
		return
	}
	samples, ok := linuxPWSamples(b.buffer)
	linuxPW.streamQueueBuffer(s.stream, b)
	if !ok {
		return
	}
	now := time.Now()
	if s.first.IsZero() {
		s.first = now
	}
	select {
	case s.frames <- AudioFrame{Samples: samples, SampleRate: linuxAudioSampleRate, Channels: linuxAudioChannels, Timestamp: now.Sub(s.first)}:
	default:
	}
}

func (s *linuxPWSession) start(excludeSelf bool) bool {
	p := &linuxPW
	const name = "nsgo-screencapture-audio"
	s.loop = p.threadLoopNew(name, 0)
	if s.loop == 0 {
		return false
	}
	s.context = p.contextNew(p.threadLoopGetLoop(s.loop), 0, 0)
	if s.context == 0 {
		return false
	}
	s.core = p.contextConnect(s.context, 0, 0)
	if s.core == 0 {
		return false
	}
	linuxPWSessions.Store(s.id, s)
	props := "media.type=Audio media.category=Capture media.role=Screen node.name=" + name
	flags := uint32(pwAutoConnect | pwMapBuffers)
	if excludeSelf {
		s.graph = newLinuxPWGraph(strconv.Itoa(os.Getpid()))
		s.registry = p.coreGetRegistry(s.core, 3, 0)
		if s.registry == 0 {
			return false
		}
		hook := new(linuxPWHook)
		events := &linuxPWRegistryEvents{global: p.global, remove: p.remove}
		s.pin.Pin(hook)
		s.pin.Pin(events)
		if p.registryAddListener(s.registry, hook, events, s.id) < 0 {
			return false
		}
		props += " node.autoconnect=false stream.capture.sink=false node.dont-reconnect=true"
		flags = pwMapBuffers | pwDontReconnect
	} else {
		props += " stream.capture.sink=true"
	}
	properties := p.propertiesNewString(props)
	if properties == 0 {
		return false
	}
	s.stream = p.streamNew(s.core, name, properties)
	if s.stream == 0 {
		return false
	}
	hook := new(linuxPWHook)
	events := &linuxPWStreamEvents{version: 2, state: p.state, process: p.process}
	s.pin.Pin(hook)
	s.pin.Pin(events)
	p.streamAddListener(s.stream, hook, events, s.id)
	pod := linuxPipeWireAudioFormatPOD(linuxAudioSampleRate, linuxAudioChannels)
	s.pin.Pin(&pod)
	param := &pod[0]
	s.pin.Pin(&param)
	if p.streamConnect(s.stream, 0, pwAny, flags, &param, 1) < 0 {
		return false
	}
	s.updateCapture()
	s.started = p.threadLoopStart(s.loop) >= 0
	return s.started
}

func (s *linuxPWSession) close() {
	p := &linuxPW
	if s.started {
		// PipeWire's recursive loop mutex must be released by its owning thread.
		runtime.LockOSThread()
		p.threadLoopLock(s.loop)
	}
	linuxPWSessions.Delete(s.id)
	if s.graph != nil {
		for _, proxy := range s.graph.links {
			p.proxyDestroy(proxy)
		}
	}
	if s.stream != 0 {
		p.streamDisconnect(s.stream)
		p.streamDestroy(s.stream)
	}
	if s.registry != 0 {
		p.proxyDestroy(s.registry)
	}
	if s.core != 0 {
		p.coreDisconnect(s.core)
	}
	if s.started {
		p.threadLoopUnlock(s.loop)
		runtime.UnlockOSThread()
		p.threadLoopStop(s.loop)
	}
	if s.context != 0 {
		p.contextDestroy(s.context)
	}
	if s.loop != 0 {
		p.threadLoopDestroy(s.loop)
	}
	s.pin.Unpin()
	close(s.frames)
}

func startLinuxSystemAudio(excludeSelf bool, onAudio func(AudioFrame), stopCh, closedCh <-chan struct{}) <-chan struct{} {
	done := make(chan struct{})
	if onAudio == nil || !loadLinuxAudioCapture() {
		close(done)
		return done
	}
	s := &linuxPWSession{id: linuxPWSeq.Add(1), frames: make(chan AudioFrame, 8), failed: make(chan struct{}, 1)}
	go func() {
		defer close(done)
		for frame := range s.frames {
			onAudio(frame)
		}
	}()
	go func() {
		defer s.close()
		if s.start(excludeSelf) {
			select {
			case <-stopCh:
			case <-closedCh:
			case <-s.failed:
			}
		}
	}()
	return done
}
