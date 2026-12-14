package core

import (
	"errors"
	goruntime "runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"weak"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeAudioOutputText struct {
	ApproxTextEngine
	opened []*fakeAudioOutputBackend
}

func (f *fakeAudioOutputText) OpenAudioOutput(conf driver.AudioOutputConfig) (driver.AudioOutput, error) {
	b := &fakeAudioOutputBackend{conf: conf}
	f.opened = append(f.opened, b)
	return b, nil
}

type fakeAudioOutputBackend struct {
	conf    driver.AudioOutputConfig
	started atomic.Bool
	closed  atomic.Bool
}

func (b *fakeAudioOutputBackend) Start() error                 { b.started.Store(true); return nil }
func (b *fakeAudioOutputBackend) Pause()                       { b.started.Store(false) }
func (b *fakeAudioOutputBackend) Close()                       { b.closed.Store(true); b.started.Store(false) }
func (b *fakeAudioOutputBackend) Flush() int                   { return 12 }
func (b *fakeAudioOutputBackend) Position() (int64, time.Time) { return 48, time.Unix(10, 0) }
func (b *fakeAudioOutputBackend) Latency() time.Duration       { return 10 * time.Millisecond }
func (b *fakeAudioOutputBackend) Underruns() int               { return 2 }

func TestNewAudioOutputLifecycleAndInterrupt(t *testing.T) {
	h := &host{t: t, clock: NewManualClock(time.Unix(0, 0))}
	h.root = testRoot(RootOptions{
		Post: func(fn func()) {
			h.mu.Lock()
			h.posts = append(h.posts, fn)
			h.mu.Unlock()
		},
		Clock:  h.clock,
		Report: func(err error) { h.errs = append(h.errs, err) },
	})
	factory := &fakeAudioOutputText{}
	h.tree = NewTree(h.root, factory)
	h.tree.Resize(Size{Width: 100, Height: 100}, Geometry{})

	var out *AudioOutput
	var openErr error
	var gotInterrupts []error
	// Note: Env.CanPlayAudio is intentionally left false to verify pull PCM depends on AudioOutputFactory rather than Sound/Player availability.
	h.tree.Mount(func(cx *Scope) Node {
		out, openErr = cx.NewAudioOutput(AudioOutputConfig{
			SampleRate: 48000,
			Channels:   2,
			Render:     func([]float32) int { return 0 },
			OnInterrupt: func(err error) {
				gotInterrupts = append(gotInterrupts, err)
			},
		})
		return View{}
	})
	if openErr != nil || out == nil || len(factory.opened) != 1 {
		t.Fatalf("open: out=%v err=%v opened=%d", out, openErr, len(factory.opened))
	}
	b := factory.opened[0]

	// Interrupt is posted onto the engine goroutine.
	wantErr := errors.New("route changed")
	b.conf.Interrupt(wantErr)
	if len(gotInterrupts) != 0 {
		t.Fatal("OnInterrupt ran synchronously instead of posting to engine")
	}
	h.drain()
	if len(gotInterrupts) != 1 || !errors.Is(gotInterrupts[0], wantErr) {
		t.Fatalf("gotInterrupts = %v, want [%v]", gotInterrupts, wantErr)
	}

	// Disposing the owning scope automatically closes the output and suppresses late interrupts.
	h.root.Dispose()
	if !b.closed.Load() {
		t.Fatal("disposing owning scope did not close AudioOutput")
	}
	b.conf.Interrupt(errors.New("late"))
	h.drain()
	if len(gotInterrupts) != 1 {
		t.Fatalf("late interrupt delivered after Close: %v", gotInterrupts)
	}
	if err := out.Start(); err == nil {
		t.Fatal("Start succeeded after scope disposal closed the output")
	}
}

type fakeAudioOutputEngine struct {
	ApproxTextEngine
	opened        *fakeAudioOutput
	err           error
	enabled       int
	enabledAtOpen int
}

func (f *fakeAudioOutputEngine) OpenAudioOutput(c driver.AudioOutputConfig) (driver.AudioOutput, error) {
	f.enabledAtOpen = f.enabled
	if f.err != nil {
		return nil, f.err
	}
	f.opened = &fakeAudioOutput{conf: c}
	return f.opened, nil
}

func (f *fakeAudioOutputEngine) EnableAudio() { f.enabled++ }

type fakeAudioOutput struct {
	conf      driver.AudioOutputConfig
	started   int
	paused    int
	closed    int
	flushed   int
	frames    int64
	at        time.Time
	latency   time.Duration
	underruns int
}

func (o *fakeAudioOutput) Start() error                 { o.started++; return nil }
func (o *fakeAudioOutput) Pause()                       { o.paused++ }
func (o *fakeAudioOutput) Close()                       { o.closed++ }
func (o *fakeAudioOutput) Flush() int                   { o.flushed++; return 128 }
func (o *fakeAudioOutput) Position() (int64, time.Time) { return o.frames, o.at }
func (o *fakeAudioOutput) Latency() time.Duration       { return o.latency }
func (o *fakeAudioOutput) Underruns() int               { return o.underruns }

func TestAudioOutputFactoryOpensWithoutCanPlayAudio(t *testing.T) {
	eng := &fakeAudioOutputEngine{}
	var posts []func()
	root := testRoot(RootOptions{
		Post: func(fn func()) { posts = append(posts, fn) },
	})
	tree := NewTree(root, eng)
	tree.Resize(Size{Width: 100, Height: 100}, Geometry{})
	// Leave Environment.Audio false (like Web before ItemAudio lands) and verify driver.AudioOutputFactory still opens.
	var out *AudioOutput
	var openErr error
	var interrupted []error
	tree.Mount(func(cx *Scope) Node {
		out, openErr = cx.NewAudioOutput(AudioOutputConfig{
			SampleRate: 48000,
			Channels:   2,
			Latency:    10 * time.Millisecond,
			Render:     func(buf []float32) int { return len(buf) / 2 },
			OnInterrupt: func(err error) {
				interrupted = append(interrupted, err)
			},
		})
		return View{}
	})
	if openErr != nil || out == nil || eng.opened == nil {
		t.Fatalf("NewAudioOutput = (%v, %v), opened=%v", out, openErr, eng.opened)
	}
	// The pull-PCM output is one more audio entry point, so it enables Audio before the factory opens the stream.
	if eng.enabled != 1 || eng.enabledAtOpen != 1 {
		t.Fatalf("EnableAudio calls = %d (at open %d), want 1 before open", eng.enabled, eng.enabledAtOpen)
	}
	if err := out.Start(); err != nil || eng.opened.started != 1 {
		t.Fatalf("Start = %v, started=%d", err, eng.opened.started)
	}
	eng.opened.frames = 1024
	eng.opened.at = time.Unix(100, 0)
	eng.opened.latency = 15 * time.Millisecond
	eng.opened.underruns = 2
	if f, at := out.Position(); f != 1024 || !at.Equal(time.Unix(100, 0)) {
		t.Fatalf("Position = (%d, %v)", f, at)
	}
	if out.Latency() != 15*time.Millisecond || out.Underruns() != 2 || out.Flush() != 128 {
		t.Fatalf("Latency=%v Underruns=%d Flush", out.Latency(), out.Underruns())
	}
	// Interrupt runs via owner.Post and is delivered before Close.
	intrErr := errors.New("interrupted")
	eng.opened.conf.Interrupt(intrErr)
	for _, fn := range posts {
		fn()
	}
	posts = nil
	if len(interrupted) != 1 || !errors.Is(interrupted[0], intrErr) {
		t.Fatalf("interrupted = %v, want [%v]", interrupted, intrErr)
	}

	// Scope disposal closes the output, and interrupts after Close are suppressed.
	out.Pause()
	if eng.opened.paused != 1 {
		t.Fatalf("paused = %d, want 1", eng.opened.paused)
	}
	root.Dispose()
	if eng.opened.closed != 1 {
		t.Fatalf("dispose closed = %d, want 1", eng.opened.closed)
	}
	if err := out.Start(); err == nil {
		t.Fatal("Start after Close succeeded")
	}
	eng.opened.conf.Interrupt(errors.New("late"))
	for _, fn := range posts {
		fn()
	}
	if len(interrupted) != 1 {
		t.Fatalf("interrupt delivered after Close: %v", interrupted)
	}
}

func TestAudioOutputValidation(t *testing.T) {
	eng := &fakeAudioOutputEngine{}
	root := testRoot(RootOptions{})
	tree := NewTree(root, eng)
	tree.Resize(Size{Width: 100, Height: 100}, Geometry{})
	noop := func(buf []float32) int { return 0 }
	cases := []AudioOutputConfig{
		{SampleRate: 0, Channels: 2, Render: noop},
		{SampleRate: 48000, Channels: 0, Render: noop},
		{SampleRate: 48000, Channels: 3, Render: noop},
		{SampleRate: 48000, Channels: 2, Render: nil},
		{SampleRate: 48000, Channels: 2, Latency: -time.Millisecond, Render: noop},
	}
	tree.Mount(func(cx *Scope) Node {
		for i, c := range cases {
			if _, err := cx.NewAudioOutput(c); !errors.Is(err, AudioNotSupported) {
				t.Errorf("case %d: got %v, want AudioNotSupported", i, err)
			}
		}
		return View{}
	})
}

func TestAudioOutputMonoDownmix(t *testing.T) {
	eng := &fakeAudioOutputEngine{}
	root := testRoot(RootOptions{})
	tree := NewTree(root, eng)
	tree.Resize(Size{Width: 100, Height: 100}, Geometry{})

	var appScope *Scope
	tree.Mount(func(cx *Scope) Node {
		appScope = cx
		_, err := cx.NewAudioOutput(AudioOutputConfig{
			SampleRate: 48000,
			Channels:   2,
			Render: func(buf []float32) int {
				// Panned fully left: L=1.0, R=0.0.
				for i := 0; i+1 < len(buf); i += 2 {
					buf[i] = 1.0
					buf[i+1] = 0.0
				}
				return len(buf) / 2
			},
		})
		if err != nil {
			t.Fatalf("NewAudioOutput: %v", err)
		}
		return View{}
	})

	buf := make([]float32, 8)
	eng.opened.conf.Render(buf)
	if buf[0] != 1.0 || buf[1] != 0.0 {
		t.Fatalf("stereo render = %v, want L=1 R=0", buf[:2])
	}

	appScope.SetAudioMonoOutput(true)
	eng.opened.conf.Render(buf)
	for i := 0; i < len(buf); i += 2 {
		if buf[i] != 0.5 || buf[i+1] != 0.5 {
			t.Fatalf("mono render frame %d = (%v, %v), want (0.5, 0.5)", i/2, buf[i], buf[i+1])
		}
	}
	if allocs := testing.AllocsPerRun(100, func() { eng.opened.conf.Render(buf) }); allocs != 0 {
		t.Fatalf("mono render allocated %v times, want 0", allocs)
	}

	appScope.SetAudioMonoOutput(false)
	eng.opened.conf.Render(buf)
	if buf[0] != 1.0 || buf[1] != 0.0 {
		t.Fatalf("restored stereo render = %v, want L=1 R=0", buf[:2])
	}
}

func TestAudioOutputForwardsDeviceAndSession(t *testing.T) {
	eng := &fakeAudioOutputEngine{}
	root := testRoot(RootOptions{})
	tree := NewTree(root, eng)
	tree.Resize(Size{Width: 100, Height: 100}, Geometry{})
	tree.Mount(func(cx *Scope) Node {
		for _, tc := range []struct {
			device  string
			session AudioSession
		}{
			{"usb-dac", AudioSessionPlayback},
			{"", AudioSessionVoiceChat},
		} {
			out, err := cx.NewAudioOutput(AudioOutputConfig{
				SampleRate: 48000,
				Channels:   1,
				Device:     tc.device,
				Session:    tc.session,
				Render:     func(buf []float32) int { return len(buf) },
			})
			if err != nil {
				t.Fatalf("NewAudioOutput(%+v): %v", tc, err)
			}
			if eng.opened.conf.Device != tc.device || eng.opened.conf.Session != tc.session {
				t.Fatalf("forwarded = (%q, %v), want (%q, %v)", eng.opened.conf.Device, eng.opened.conf.Session, tc.device, tc.session)
			}
			out.Close()
		}
		return View{}
	})
}

func TestAudioOutputCloseReleasesRefsAndBoundsCleanups(t *testing.T) {
	r := testRoot(RootOptions{})
	defer r.Dispose()
	f := &fakeAudioOutputText{}
	tr := NewTree(r, f)
	tr.SetEnvironment(Environment{OS: OSWeb, PageURL: "https://app.example/start"})
	var c *Scope
	tr.Mount(func(cx *Scope) Node { c = cx.Child(); return View{} })
	priorCleanups := len(c.cleanups)

	var outRefs []weak.Pointer[AudioOutput]
	var renderRefs []weak.Pointer[audioRetainPayload]
	var intrRefs []weak.Pointer[audioRetainPayload]
	for range 32 {
		rp := new(audioRetainPayload)
		ip := new(audioRetainPayload)
		o, err := c.NewAudioOutput(AudioOutputConfig{
			SampleRate:  48000,
			Channels:    2,
			Render:      func([]float32) int { rp[0]++; return 0 },
			OnInterrupt: func(error) { ip[0]++ },
		})
		if err != nil {
			t.Fatal(err)
		}
		outRefs = append(outRefs, weak.Make(o))
		renderRefs = append(renderRefs, weak.Make(rp))
		intrRefs = append(intrRefs, weak.Make(ip))
		o.Close()
		o.Close()
		clear(f.opened)
		f.opened = nil
	}

	// Owner retains at most one shared output-set cleanup (empty) and zero outputs/callbacks.
	if got := len(c.cleanups); got > priorCleanups+1 {
		t.Fatalf("len(c.cleanups) = %d after 32 open/close cycles, want <= %d", got, priorCleanups+1)
	}
	if set := r.rt.audioState().outputSets[c]; set != nil {
		set.mu.Lock()
		n := len(set.outputs)
		set.mu.Unlock()
		if n != 0 {
			t.Fatalf("live outputs in set = %d, want 0", n)
		}
	}
	if live := countLiveWeak(outRefs); live != 0 {
		t.Fatalf("closed AudioOutputs still reachable = %d, want 0", live)
	}
	if live := countLiveWeak(renderRefs); live != 0 {
		t.Fatalf("closed AudioOutput Render captures still reachable = %d, want 0", live)
	}
	if live := countLiveWeak(intrRefs); live != 0 {
		t.Fatalf("closed AudioOutput OnInterrupt captures still reachable = %d, want 0", live)
	}

	c.Dispose()
	if _, ok := r.rt.audioState().outputSets[c]; ok {
		t.Fatal("disposed scope still present in audioState.outputSets")
	}
	if len(c.cleanups) != 0 {
		t.Fatalf("disposed scope cleanups = %d, want 0", len(c.cleanups))
	}
	goruntime.KeepAlive(tr)
	goruntime.KeepAlive(c)
}

func TestAudioOutputOwnershipDistinctionAndCloseAtMostOnce(t *testing.T) {
	eng := &fakeAudioOutputEngine{}
	root := testRoot(RootOptions{})
	defer root.Dispose()
	tree := NewTree(root, eng)
	tree.SetEnvironment(Environment{Audio: true})
	tree.Resize(Size{Width: 100, Height: 100}, Geometry{})

	var app *Scope
	var child *Scope
	var out *AudioOutput
	var player *AudioPlayer
	tree.Mount(func(cx *Scope) Node {
		app = cx
		child = cx.Child()
		child.Run(func() {
			// AudioPlayer binds to explicit scope (app), while AudioOutput binds to running owner (child).
			player = app.NewAudioPlayer(AudioSource{URI: "asset:song.mp3"}, AudioPlayerOptions{})
			var err error
			out, err = app.NewAudioOutput(AudioOutputConfig{
				SampleRate: 48000,
				Channels:   1,
				Render:     func([]float32) int { return 0 },
			})
			if err != nil {
				t.Fatalf("NewAudioOutput: %v", err)
			}
		})
		return View{}
	})
	backend := eng.opened

	// Disposing child closes AudioOutput (owned by running owner) while keeping AudioPlayer (owned by explicit app scope).
	child.Dispose()
	if backend.closed != 1 {
		t.Fatalf("backend.closed after child.Dispose = %d, want 1", backend.closed)
	}
	if player.closed {
		t.Fatal("AudioPlayer owned by explicit app scope was closed by child disposal")
	}
	// Repeated explicit close does not close backend again.
	out.Close()
	out.Close()
	if backend.closed != 1 {
		t.Fatalf("backend.closed after repeated Close = %d, want 1", backend.closed)
	}

	// Explicit close followed by owner disposal closes backend at most once.
	child2 := app.Child()
	var out2 *AudioOutput
	child2.Run(func() {
		var err error
		out2, err = app.NewAudioOutput(AudioOutputConfig{
			SampleRate: 48000,
			Channels:   1,
			Render:     func([]float32) int { return 0 },
		})
		if err != nil {
			t.Fatalf("NewAudioOutput 2: %v", err)
		}
	})
	backend2 := eng.opened
	out2.Close()
	out2.Close()
	child2.Dispose()
	if backend2.closed != 1 {
		t.Fatalf("backend2.closed after explicit Close + Dispose = %d, want 1", backend2.closed)
	}
}

func TestAudioOutputCloseOffEngineGoroutineIsRaceFree(t *testing.T) {
	eng := &fakeAudioOutputText{}
	root := testRoot(RootOptions{})
	defer root.Dispose()
	tree := NewTree(root, eng)
	tree.Resize(Size{Width: 100, Height: 100}, Geometry{})

	var owner *Scope
	tree.Mount(func(cx *Scope) Node {
		owner = cx.Child()
		return View{}
	})

	// Open outputs on the engine goroutine and close them concurrently from another goroutine
	// while the engine goroutine mutates owner.cleanups, verifying Close never touches owner.cleanups.
	const n = 32
	outs := make([]*AudioOutput, n)
	for i := range n {
		o, err := owner.NewAudioOutput(AudioOutputConfig{
			SampleRate: 48000,
			Channels:   1,
			Render:     func([]float32) int { return 0 },
		})
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		outs[i] = o
	}

	var wg sync.WaitGroup
	wg.Go(func() {
		for _, o := range outs {
			o.Close()
			o.Close()
		}
	})
	for range 64 {
		cl := owner.addCleanup(func() {})
		cl.remove()
	}
	wg.Wait()

	for i, b := range eng.opened {
		if !b.closed.Load() {
			t.Fatalf("backend %d not closed", i)
		}
	}
	owner.Dispose()
}
