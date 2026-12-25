package main

import (
	"slices"
	"strings"
	"testing"
)

func TestGridEnvironment(t *testing.T) {
	if got := gridEnvironment("quotes", 20, 15); len(got) != 0 {
		t.Fatalf("gridEnvironment for quotes = %v, want no overrides", got)
	}
	if got, want := gridEnvironment("grid", 20, 15), []string{"NSGO_GRID_COLS=20", "NSGO_GRID_ROWS=15"}; !slices.Equal(got, want) {
		t.Fatalf("gridEnvironment = %v, want %v", got, want)
	}
	if got, want := gridEnvironment("grid", 0, 15), []string{"NSGO_GRID_ROWS=15"}; !slices.Equal(got, want) {
		t.Fatalf("gridEnvironment with default columns = %v, want %v", got, want)
	}
}

func TestMeasureCaseMissingBaseline(t *testing.T) {
	bins := map[string]map[string]string{
		"nsgo": {"counter": "/bin/nsgo-counter"},
	}
	got, rest, hasRest := measureCase(
		"counter",
		[]string{"nsgo"},
		bins,
		2,
		func() (float64, bool) { return 0, false },
		func(fw, bin string) (*Measure, error) {
			return &Measure{Startup: 100.5, Memory: 3000, CPU: 1.2, Compositor: 12, hasCompositor: true}, nil
		},
		nil,
	)
	if hasRest || rest != 0 {
		t.Fatalf("rest = (%v, %v), want (0, false)", rest, hasRest)
	}
	m := got["nsgo"]
	if m == nil {
		t.Fatal("missing nsgo measure")
	}
	if m.Compositor != 0 || m.hasCompositor {
		t.Fatalf("compositor = (%v, %v), want (0, false) when baseline is missing", m.Compositor, m.hasCompositor)
	}
	if m.Startup != 100.5 || m.Memory != 3000 || m.CPU != 1.2 {
		t.Fatalf("other metrics = %+v, want Startup=100.5 Memory=3000 CPU=1.2", m)
	}

	b, err := encode(&Results{
		Schema:           schema,
		Date:             "2026-12-10",
		Machine:          Machine{OS: "linux", Arch: "amd64", CPU: "A CPU", Memory: 1 << 34},
		Runs:             2,
		Seconds:          10,
		Versions:         map[string]string{"nsgo": "abcdef0"},
		Size:             map[string]int64{"nsgo": 1000},
		Cases:            map[string]map[string]*Measure{"counter": got},
		CompositorAtRest: map[string]float64{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), `"compositor"`) || strings.Contains(string(b), `"compositorAtRest"`) {
		t.Fatalf("encoded results unexpectedly contain compositor fields:\n%s", b)
	}
	if err := checkResults("linux.json", b); err != nil {
		t.Fatalf("checkResults failed on missing-baseline results: %v", err)
	}
}

func TestMeasureCaseZeroBaseline(t *testing.T) {
	bins := map[string]map[string]string{
		"nsgo": {"list": "/bin/nsgo-list"},
	}
	raws := []float64{4.1, 4.5, 4.3}
	run := 0
	got, rest, hasRest := measureCase(
		"list",
		[]string{"nsgo"},
		bins,
		len(raws),
		func() (float64, bool) { return 0, true },
		func(fw, bin string) (*Measure, error) {
			v := raws[run]
			run++
			return &Measure{Startup: 80, Memory: 5000, CPU: 9.5, Compositor: v, hasCompositor: true, FPS: 60}, nil
		},
		nil,
	)
	if !hasRest || rest != 0 {
		t.Fatalf("rest = (%v, %v), want (0, true)", rest, hasRest)
	}
	m := got["nsgo"]
	if m.Compositor != 4.3 || !m.hasCompositor {
		t.Fatalf("compositor = (%v, %v), want (4.3, true)", m.Compositor, m.hasCompositor)
	}

	b, err := encode(&Results{
		Schema:           schema,
		Date:             "2026-12-10",
		Machine:          Machine{OS: "linux", Arch: "amd64", CPU: "A CPU", Memory: 1 << 34},
		Runs:             len(raws),
		Seconds:          10,
		Versions:         map[string]string{"nsgo": "abcdef0"},
		Size:             map[string]int64{"nsgo": 1000},
		Cases:            map[string]map[string]*Measure{"list": got},
		CompositorAtRest: map[string]float64{"list": rest},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := checkResults("linux.json", b); err != nil {
		t.Fatalf("checkResults failed on zero-baseline results: %v", err)
	}
}

func TestMeasureCaseMixedCompositorReads(t *testing.T) {
	bins := map[string]map[string]string{
		"nsgo": {"list": "/bin/nsgo-list"},
	}

	t.Run("mixed baseline availability does not bias median or drop metrics", func(t *testing.T) {
		baselines := []struct {
			v  float64
			ok bool
		}{
			{0, false},
			{5, true},
			{5, true},
		}
		runs := []*Measure{
			{Startup: 100, Memory: 1000, CPU: 10, Compositor: 50, hasCompositor: true, FPS: 60},
			{Startup: 110, Memory: 2000, CPU: 20, Compositor: 15, hasCompositor: true, FPS: 60},
			{Startup: 120, Memory: 3000, CPU: 30, Compositor: 17, hasCompositor: true, FPS: 60},
		}
		bIdx, mIdx := 0, 0
		got, rest, hasRest := measureCase(
			"list",
			[]string{"nsgo"},
			bins,
			3,
			func() (float64, bool) {
				b := baselines[bIdx]
				bIdx++
				return b.v, b.ok
			},
			func(fw, bin string) (*Measure, error) {
				m := runs[mIdx]
				mIdx++
				return m, nil
			},
			nil,
		)
		if !hasRest || rest != 5 {
			t.Fatalf("rest = (%v, %v), want (5, true)", rest, hasRest)
		}
		m := got["nsgo"]
		if m.Startup != 110 || m.Memory != 2000 || m.CPU != 20 || m.FPS != 60 {
			t.Fatalf("unrelated metrics = %+v, want Startup=110 Memory=2000 CPU=20 FPS=60", m)
		}
		if m.Compositor != 11 || !m.hasCompositor {
			t.Fatalf("compositor = (%v, %v), want (11, true) from paired deltas [10, 12]", m.Compositor, m.hasCompositor)
		}
	})

	t.Run("failed compositor read in measure does not inject zero into median", func(t *testing.T) {
		runs := []*Measure{
			{Startup: 100, Memory: 1000, CPU: 10, hasCompositor: false, FPS: 60},
			{Startup: 110, Memory: 2000, CPU: 20, Compositor: 15, hasCompositor: true, FPS: 60},
			{Startup: 120, Memory: 3000, CPU: 30, Compositor: 17, hasCompositor: true, FPS: 60},
		}
		mIdx := 0
		got, rest, hasRest := measureCase(
			"list",
			[]string{"nsgo"},
			bins,
			3,
			func() (float64, bool) { return 5, true },
			func(fw, bin string) (*Measure, error) {
				m := runs[mIdx]
				mIdx++
				return m, nil
			},
			nil,
		)
		if !hasRest || rest != 5 {
			t.Fatalf("rest = (%v, %v), want (5, true)", rest, hasRest)
		}
		m := got["nsgo"]
		if m.Startup != 110 || m.Memory != 2000 || m.CPU != 20 || m.FPS != 60 {
			t.Fatalf("unrelated metrics = %+v, want Startup=110 Memory=2000 CPU=20 FPS=60", m)
		}
		if m.Compositor != 11 || !m.hasCompositor {
			t.Fatalf("compositor = (%v, %v), want (11, true) from paired deltas [10, 12]", m.Compositor, m.hasCompositor)
		}
	})

	t.Run("measured zero delta is kept in median", func(t *testing.T) {
		runs := []*Measure{
			{Startup: 100, Memory: 1000, CPU: 10, Compositor: 4, hasCompositor: true, FPS: 60},
			{Startup: 110, Memory: 2000, CPU: 20, Compositor: 15, hasCompositor: true, FPS: 60},
			{Startup: 120, Memory: 3000, CPU: 30, Compositor: 17, hasCompositor: true, FPS: 60},
		}
		mIdx := 0
		got, _, _ := measureCase(
			"list",
			[]string{"nsgo"},
			bins,
			3,
			func() (float64, bool) { return 5, true },
			func(fw, bin string) (*Measure, error) {
				m := runs[mIdx]
				mIdx++
				return m, nil
			},
			nil,
		)
		m := got["nsgo"]
		if m.Compositor != 10 || !m.hasCompositor {
			t.Fatalf("compositor = (%v, %v), want (10, true) from paired deltas [0, 10, 12]", m.Compositor, m.hasCompositor)
		}
	})

	t.Run("unpaired baseline and compositor reads omit compositor", func(t *testing.T) {
		baselines := []struct {
			v  float64
			ok bool
		}{
			{5, true},
			{0, false},
		}
		runs := []*Measure{
			{Startup: 100, Memory: 1000, CPU: 10, hasCompositor: false, FPS: 60},
			{Startup: 120, Memory: 3000, CPU: 30, Compositor: 25, hasCompositor: true, FPS: 60},
		}
		bIdx, mIdx := 0, 0
		got, rest, hasRest := measureCase(
			"list",
			[]string{"nsgo"},
			bins,
			2,
			func() (float64, bool) {
				b := baselines[bIdx]
				bIdx++
				return b.v, b.ok
			},
			func(fw, bin string) (*Measure, error) {
				m := runs[mIdx]
				mIdx++
				return m, nil
			},
			nil,
		)
		if !hasRest || rest != 5 {
			t.Fatalf("rest = (%v, %v), want (5, true)", rest, hasRest)
		}
		m := got["nsgo"]
		if m.Startup != 110 || m.Memory != 2000 || m.CPU != 20 || m.FPS != 60 {
			t.Fatalf("unrelated metrics = %+v, want Startup=110 Memory=2000 CPU=20 FPS=60", m)
		}
		if m.Compositor != 0 || m.hasCompositor {
			t.Fatalf("compositor = (%v, %v), want (0, false) when no run has both readings", m.Compositor, m.hasCompositor)
		}
	})
}
