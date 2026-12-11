// Command report reads the traces run.sh wrote for each app and prints their frame pacing side by side: the interval between presented frames, FrameTimeline's jank, the UI thread's and RenderThread's time a frame, and each thread group's CPU, overall and by phase of fling.sh ([README](../README.md)).
//
//	go run ./android-list/report -tp trace_processor_shell nsgo=DIR recyclerview=DIR nsh=DIR
package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// maxIntervalMs is the longest gap between two presented frames that still counts as an interval: fling.sh keeps the list moving from its first stroke until the last glide ends, so a longer gap is the list at rest after it.
const maxIntervalMs = 250

var packageName = regexp.MustCompile(`^[A-Za-z0-9_.]+$`)

func main() {
	tp := flag.String("tp", "trace_processor_shell", "Perfetto's trace_processor_shell")
	asJSON := flag.Bool("json", false, "print the results as JSON instead of Markdown")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: report [-tp PATH] [-json] NAME=DIR...")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	var apps []*app
	for _, arg := range flag.Args() {
		name, dir, ok := strings.Cut(arg, "=")
		if !ok {
			fmt.Fprintf(os.Stderr, "report: %q is not NAME=DIR\n", arg)
			os.Exit(2)
		}
		a, err := load(*tp, name, dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "report: %s: %v\n", name, err)
			os.Exit(1)
		}
		apps = append(apps, a)
	}
	if *asJSON {
		out := make([]summary, len(apps))
		for i, a := range apps {
			out[i] = a.summary()
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintln(os.Stderr, "report:", err)
			os.Exit(1)
		}
		return
	}
	markdown(os.Stdout, apps)
}

// frame is one frame of the app's window, as FrameTimeline and atrace record it.
type frame struct {
	phase      string
	expectedTs int64
	presentTs  int64 // 0 when it never reached the screen
	jankType   string
	uiMs       float64 // Choreographer#doFrame; -1 when the trace has none for the frame
	renderMs   float64 // RenderThread's DrawFrames; -1 when the trace has none for the frame
	flushMs    float64 // DrawFrames' flush commands, issuing the frame's GPU work
	dequeueMs  float64 // DrawFrames' dequeueBuffer, waiting for a buffer the screen has let go of
}

// app is every run of one app.
type app struct {
	name, pkg string
	device    map[string]string
	periodMs  float64
	runs      int
	frames    []frame
	intervals map[string][]float64 // by phase, "" for all
	cpuNs     map[string]float64   // by thread group
	windowNs  float64              // the time cpuNs was summed over, all runs
	gfx       gfxinfo
}

func load(tp, name, dir string) (*app, error) {
	device, err := readDevice(filepath.Join(dir, "device.txt"))
	if err != nil {
		return nil, err
	}
	pkg, _, _ := strings.Cut(device["package"], " ")
	if !packageName.MatchString(pkg) {
		return nil, fmt.Errorf("device.txt names no package")
	}
	hz := 60.0
	if m := regexp.MustCompile(`refreshRate=([0-9.]+)`).FindStringSubmatch(device["display"]); m != nil {
		hz, _ = strconv.ParseFloat(m[1], 64)
	}
	a := &app{name: name, pkg: pkg, device: device, periodMs: 1000 / hz, intervals: map[string][]float64{}, cpuNs: map[string]float64{}}
	traces, _ := filepath.Glob(filepath.Join(dir, "run-*.pftrace"))
	slices.Sort(traces)
	if len(traces) == 0 {
		return nil, fmt.Errorf("no run-*.pftrace in %s", dir)
	}
	for _, trace := range traces {
		base := strings.TrimSuffix(trace, ".pftrace")
		marks, err := readMarks(base + "-marks.txt")
		if err != nil {
			return nil, err
		}
		if err := a.addRun(tp, trace, marks); err != nil {
			return nil, fmt.Errorf("%s: %w", trace, err)
		}
		if data, err := os.ReadFile(base + "-gfxinfo.txt"); err == nil {
			a.gfx.add(parseGfxinfo(data))
		}
		a.runs++
	}
	return a, nil
}

// mark is when a phase of fling.sh started, in ns of CLOCK_BOOTTIME; the last is "end".
type mark struct {
	name string
	ts   int64
}

func readMarks(path string) ([]mark, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var marks []mark
	for line := range strings.Lines(string(data)) {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		s, err := strconv.ParseFloat(f[1], 64)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", path, err)
		}
		marks = append(marks, mark{f[0], int64(s * 1e9)})
	}
	if len(marks) < 2 || marks[len(marks)-1].name != "end" {
		return nil, fmt.Errorf("%s: want phase marks ending with end", path)
	}
	return marks, nil
}

func phaseAt(marks []mark, ts int64) string {
	if ts < marks[0].ts || ts >= marks[len(marks)-1].ts {
		return ""
	}
	name := marks[0].name
	for _, m := range marks[:len(marks)-1] {
		if ts >= m.ts {
			name = m.name
		}
	}
	return name
}

const framesQuery = `
with app as (select upid, pid from process where name = '{pkg}'),
sf as (select upid from process where name = '/system/bin/surfaceflinger'),
present as (
  select display_frame_token tok, max(ts + dur) at from actual_frame_timeline_slice
  where upid in (select upid from sf) group by display_frame_token),
ui as (
  select cast(substr(s.name, 23) as int) tok, max(s.dur) dur from slice s
  join thread_track tt on s.track_id = tt.id join thread t using (utid)
  where t.tid = (select pid from app) and s.name glob 'Choreographer#doFrame *' group by tok),
rt as (
  select cast(substr(s.name, 12) as int) tok, max(s.dur) dur from slice s
  join thread_track tt on s.track_id = tt.id join thread t using (utid)
  where t.upid = (select upid from app) and t.name = 'RenderThread' and s.name glob 'DrawFrames *' group by tok),
rtpart as (
  select cast(substr(p.name, 12) as int) tok,
    sum(iif(c.name = 'flush commands', c.dur, 0)) flush, sum(iif(c.name = 'dequeueBuffer', c.dur, 0)) dequeue
  from slice c join slice p on c.parent_id = p.id
  join thread_track tt on p.track_id = tt.id join thread t using (utid)
  where t.upid = (select upid from app) and t.name = 'RenderThread' and p.name glob 'DrawFrames *' group by tok),
e as (
  select surface_frame_token tok, min(ts) ts from expected_frame_timeline_slice
  where upid = (select upid from app) group by tok)
select e.ts expected_ts, coalesce(p.at, 0) present_ts, a.present_type, a.jank_type,
  coalesce(ui.dur, -1) ui_ns, coalesce(rt.dur, -1) rt_ns, coalesce(rtpart.flush, -1) flush_ns, coalesce(rtpart.dequeue, -1) dequeue_ns
from actual_frame_timeline_slice a
join e on e.tok = a.surface_frame_token
left join present p on p.tok = a.display_frame_token
left join ui on ui.tok = a.surface_frame_token
left join rt on rt.tok = a.surface_frame_token
left join rtpart on rtpart.tok = a.surface_frame_token
where a.upid = (select upid from app) and a.layer_name glob 'TX - {pkg}/*'
order by e.ts`

// The app's own process, and the Go engine's beside it, whose name is the path of the app's library.
const cpuQuery = `
select p.pid, p.name pname, t.tid, coalesce(t.name, '') tname,
  sum(max(0, min(s.ts + s.dur, {t1}) - max(s.ts, {t0}))) cpu_ns
from sched s join thread t using (utid) join process p using (upid)
where (p.name = '{pkg}' or p.name glob '/data/app/*/{pkg}-*') and s.ts < {t1} and s.ts + s.dur > {t0}
group by t.utid`

func (a *app) addRun(tp, trace string, marks []mark) error {
	rows, err := query(tp, trace, strings.ReplaceAll(framesQuery, "{pkg}", a.pkg))
	if err != nil {
		return err
	}
	var presents = map[string][]int64{}
	for _, r := range rows {
		f := frame{
			expectedTs: atoi(r["expected_ts"]),
			presentTs:  atoi(r["present_ts"]),
			jankType:   r["jank_type"],
			uiMs:       ms(r["ui_ns"]),
			renderMs:   ms(r["rt_ns"]),
			flushMs:    ms(r["flush_ns"]),
			dequeueMs:  ms(r["dequeue_ns"]),
		}
		f.phase = phaseAt(marks, f.expectedTs)
		if f.phase == "" {
			continue
		}
		if r["present_type"] == "Dropped Frame" {
			f.presentTs = 0
		}
		a.frames = append(a.frames, f)
		if f.presentTs > 0 {
			presents[""] = append(presents[""], f.presentTs)
			presents[f.phase] = append(presents[f.phase], f.presentTs)
		}
	}
	if len(a.frames) == 0 {
		return errors.New("no frames of the app's window between the marks")
	}
	for phase, ts := range presents {
		slices.Sort(ts)
		ts = slices.Compact(ts)
		for i := 1; i < len(ts); i++ {
			if d := float64(ts[i]-ts[i-1]) / 1e6; d <= maxIntervalMs {
				a.intervals[phase] = append(a.intervals[phase], d)
			}
		}
	}

	t0, t1 := marks[0].ts, marks[len(marks)-1].ts
	q := strings.NewReplacer("{pkg}", a.pkg, "{t0}", strconv.FormatInt(t0, 10), "{t1}", strconv.FormatInt(t1, 10)).Replace(cpuQuery)
	rows, err = query(tp, trace, q)
	if err != nil {
		return err
	}
	main := ""
	for _, r := range rows {
		if r["pname"] == a.pkg {
			main = r["pid"]
		}
	}
	for _, r := range rows {
		a.cpuNs[threadGroup(r, main)] += float64(atoi(r["cpu_ns"]))
	}
	a.windowNs += float64(t1 - t0)
	return nil
}

// threadGroup names the stage a thread's CPU counts for.
func threadGroup(r map[string]string, mainPid string) string {
	switch {
	case r["pid"] != mainPid:
		return "go"
	case r["tid"] == mainPid:
		return "ui"
	case r["tname"] == "RenderThread":
		return "render"
	case r["tname"] == "nsgo-reader":
		return "ipc"
	}
	return "other"
}

func query(tp, trace, sql string) ([]map[string]string, error) {
	f, err := os.CreateTemp("", "report-*.sql")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(sql); err != nil {
		return nil, err
	}
	f.Close()
	var stderr bytes.Buffer
	cmd := exec.Command(tp, "-q", f.Name(), trace)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("trace_processor_shell: %v: %s", err, stderr.Bytes())
	}
	recs, err := csv.NewReader(bytes.NewReader(out)).ReadAll()
	if err != nil || len(recs) == 0 {
		return nil, fmt.Errorf("trace_processor_shell printed no table: %v", err)
	}
	rows := make([]map[string]string, 0, len(recs)-1)
	for _, rec := range recs[1:] {
		row := make(map[string]string, len(rec))
		for i, v := range rec {
			row[recs[0][i]] = v
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func atoi(s string) int64 {
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}

func ms(ns string) float64 {
	v := atoi(ns)
	if v < 0 {
		return -1
	}
	return float64(v) / 1e6
}

func readDevice(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for sc.Scan() {
		if k, v, ok := strings.Cut(sc.Text(), ": "); ok {
			m[k] = v
		}
	}
	return m, nil
}

// gfxinfo is dumpsys gfxinfo's summary of the frames since run.sh reset it, summed over runs.
type gfxinfo struct {
	frames, janky      int
	p50, p90, p95, p99 []float64
}

var (
	gfxTotal = regexp.MustCompile(`(?m)^Total frames rendered: (\d+)`)
	gfxJanky = regexp.MustCompile(`(?m)^Janky frames: (\d+)`)
	gfxPct   = regexp.MustCompile(`(?m)^(\d+)th percentile: (\d+)ms`)
)

func parseGfxinfo(data []byte) gfxinfo {
	var g gfxinfo
	if m := gfxTotal.FindSubmatch(data); m != nil {
		g.frames, _ = strconv.Atoi(string(m[1]))
	}
	if m := gfxJanky.FindSubmatch(data); m != nil {
		g.janky, _ = strconv.Atoi(string(m[1]))
	}
	// The first block is the app's; per-window blocks follow it.
	for _, m := range gfxPct.FindAllSubmatch(data, 4) {
		v, _ := strconv.ParseFloat(string(m[2]), 64)
		switch string(m[1]) {
		case "50":
			g.p50 = append(g.p50, v)
		case "90":
			g.p90 = append(g.p90, v)
		case "95":
			g.p95 = append(g.p95, v)
		case "99":
			g.p99 = append(g.p99, v)
		}
	}
	return g
}

func (g *gfxinfo) add(o gfxinfo) {
	g.frames += o.frames
	g.janky += o.janky
	g.p50 = append(g.p50, o.p50...)
	g.p90 = append(g.p90, o.p90...)
	g.p95 = append(g.p95, o.p95...)
	g.p99 = append(g.p99, o.p99...)
}

// summary is what the report prints of one app.
type summary struct {
	Name        string             `json:"name"`
	Package     string             `json:"package"`
	Device      map[string]string  `json:"device"`
	Runs        int                `json:"runs"`
	PeriodMs    float64            `json:"period_ms"`
	Frames      int                `json:"frames"`
	Interval    pcts               `json:"interval_ms"`
	MaxInterval float64            `json:"max_interval_ms"`
	LongPct     float64            `json:"long_interval_pct"`
	JankPct     float64            `json:"jank_pct"`
	AppJankPct  float64            `json:"app_jank_pct"`
	StuffedPct  float64            `json:"buffer_stuffing_pct"`
	JankTypes   map[string]int     `json:"jank_types"`
	UI          pcts               `json:"ui_thread_ms"`
	Render      pcts               `json:"render_thread_ms"`
	Flush       pcts               `json:"flush_commands_ms"`
	Dequeue     pcts               `json:"dequeue_buffer_ms"`
	CPU         map[string]float64 `json:"cpu_pct"`
	Phases      map[string]phase   `json:"phases"`
	Gfx         gfxSummary         `json:"gfxinfo"`
}

type pcts struct {
	P50 float64 `json:"p50"`
	P95 float64 `json:"p95"`
	P99 float64 `json:"p99"`
}

type phase struct {
	Frames   int     `json:"frames"`
	Interval pcts    `json:"interval_ms"`
	LongPct  float64 `json:"long_interval_pct"`
	JankPct  float64 `json:"jank_pct"`
}

type gfxSummary struct {
	Frames   int     `json:"frames"`
	JankyPct float64 `json:"janky_pct"`
	P50      float64 `json:"p50_ms"`
	P90      float64 `json:"p90_ms"`
	P95      float64 `json:"p95_ms"`
	P99      float64 `json:"p99_ms"`
}

func (a *app) summary() summary {
	s := summary{
		Name: a.name, Package: a.pkg, Device: a.device, Runs: a.runs, PeriodMs: a.periodMs,
		Frames: len(a.frames), JankTypes: map[string]int{}, CPU: map[string]float64{}, Phases: map[string]phase{},
	}
	s.Interval = percentiles(a.intervals[""])
	if len(a.intervals[""]) > 0 {
		s.MaxInterval = slices.Max(a.intervals[""])
	}
	s.LongPct = a.longPct(a.intervals[""])
	var ui, render, flush, dequeue []float64
	jank, appJank, stuffed := 0, 0, 0
	byPhase := map[string][2]int{}
	for _, f := range a.frames {
		if f.uiMs >= 0 {
			ui = append(ui, f.uiMs)
		}
		if f.renderMs >= 0 {
			render = append(render, f.renderMs)
		}
		if f.flushMs >= 0 {
			flush = append(flush, f.flushMs)
		}
		if f.dequeueMs >= 0 {
			dequeue = append(dequeue, f.dequeueMs)
		}
		if f.jankType == "Buffer Stuffing" {
			stuffed++
		}
		c := byPhase[f.phase]
		c[0]++
		if f.jankType != "" && f.jankType != "None" {
			s.JankTypes[f.jankType]++
		}
		if isJank(f.jankType) {
			jank++
			c[1]++
			if strings.Contains(f.jankType, "App Deadline Missed") {
				appJank++
			}
		}
		byPhase[f.phase] = c
	}
	s.JankPct = pct(jank, len(a.frames))
	s.AppJankPct = pct(appJank, len(a.frames))
	s.StuffedPct = pct(stuffed, len(a.frames))
	s.UI = percentiles(ui)
	s.Render = percentiles(render)
	s.Flush = percentiles(flush)
	s.Dequeue = percentiles(dequeue)
	for group, ns := range a.cpuNs {
		s.CPU[group] = ns / a.windowNs * 100
	}
	for name, c := range byPhase {
		s.Phases[name] = phase{Frames: c[0], Interval: percentiles(a.intervals[name]), LongPct: a.longPct(a.intervals[name]), JankPct: pct(c[1], c[0])}
	}
	s.Gfx = gfxSummary{
		Frames: a.gfx.frames, JankyPct: pct(a.gfx.janky, a.gfx.frames),
		P50: median(a.gfx.p50), P90: median(a.gfx.p90), P95: median(a.gfx.p95), P99: median(a.gfx.p99),
	}
	return s
}

// isJank is whether FrameTimeline judged a frame janky. Buffer Stuffing alone is not: the app is a buffer ahead, so its frames reach the screen a refresh later than it planned, but each in its own refresh.
func isJank(t string) bool { return t != "" && t != "None" && t != "Buffer Stuffing" }

// longPct is the share of intervals longer than one and a half refresh periods: a refresh that showed no new frame.
func (a *app) longPct(intervals []float64) float64 {
	n := 0
	for _, d := range intervals {
		if d > 1.5*a.periodMs {
			n++
		}
	}
	return pct(n, len(intervals))
}

func pct(n, of int) float64 {
	if of == 0 {
		return math.NaN()
	}
	return float64(n) / float64(of) * 100
}

// percentiles takes the nearest rank.
func percentiles(v []float64) pcts {
	if len(v) == 0 {
		return pcts{math.NaN(), math.NaN(), math.NaN()}
	}
	s := slices.Clone(v)
	slices.Sort(s)
	at := func(p float64) float64 {
		i := int(math.Ceil(p/100*float64(len(s)))) - 1
		return s[max(0, min(i, len(s)-1))]
	}
	return pcts{at(50), at(95), at(99)}
}

func median(v []float64) float64 { return percentiles(v).P50 }

var phaseOrder = []string{"fling-down", "reversal", "fling-up"}

func markdown(w io.Writer, apps []*app) {
	sums := make([]summary, len(apps))
	for i, a := range apps {
		sums[i] = a.summary()
	}
	d := sums[0].Device
	fmt.Fprintf(w, "%s, %s, %s, %.2f ms a refresh; %d runs each\n\n", d["model"], d["fingerprint"], d["display"], sums[0].PeriodMs, sums[0].Runs)
	header := func(cols ...string) {
		fmt.Fprintf(w, "| %s |\n|%s\n", strings.Join(cols, " | "), strings.Repeat(" --- |", len(cols)))
	}
	header("App", "Frames", "Interval p50 / p95 / p99 (ms)", "Max (ms)", "Intervals > 1.5 refreshes", "Jank (FrameTimeline)", "App deadline missed", "Buffer stuffing", "gfxinfo janky")
	for _, s := range sums {
		fmt.Fprintf(w, "| %s | %d | %s | %.1f | %.2f%% | %.2f%% | %.2f%% | %.1f%% | %.2f%% |\n", s.Name, s.Frames, triple(s.Interval), s.MaxInterval, s.LongPct, s.JankPct, s.AppJankPct, s.StuffedPct, s.Gfx.JankyPct)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Time a frame in ms, p50 / p95 / p99; CPU in percent of one core between the first stroke and the end of the last glide.")
	fmt.Fprintln(w)
	header("App", "UI thread doFrame", "RenderThread DrawFrames", "of which flush commands", "of which dequeueBuffer", "CPU: UI", "RenderThread", "Pipe reader", "Go engine", "Other app threads")
	for _, s := range sums {
		fmt.Fprintf(w, "| %s | %s | %s | %s | %s | %s | %s | %s | %s | %s |\n", s.Name, triple(s.UI), triple(s.Render), triple(s.Flush), triple(s.Dequeue),
			cpu(s.CPU, "ui"), cpu(s.CPU, "render"), cpu(s.CPU, "ipc"), cpu(s.CPU, "go"), cpu(s.CPU, "other"))
	}
	fmt.Fprintln(w)
	header("App", "Phase", "Frames", "Interval p50 / p95 / p99 (ms)", "Intervals > 1.5 refreshes", "Jank")
	for _, s := range sums {
		for _, name := range phaseOrder {
			p := s.Phases[name]
			fmt.Fprintf(w, "| %s | %s | %d | %s | %.2f%% | %.2f%% |\n", s.Name, name, p.Frames, triple(p.Interval), p.LongPct, p.JankPct)
		}
	}
	fmt.Fprintln(w)
	for _, s := range sums {
		if len(s.JankTypes) == 0 {
			continue
		}
		types := make([]string, 0, len(s.JankTypes))
		for t, n := range s.JankTypes {
			types = append(types, fmt.Sprintf("%s %d", t, n))
		}
		slices.Sort(types)
		fmt.Fprintf(w, "- %s jank types: %s\n", s.Name, strings.Join(types, ", "))
	}
}

func triple(p pcts) string {
	if math.IsNaN(p.P50) {
		return "-"
	}
	return fmt.Sprintf("%.2f / %.2f / %.2f", p.P50, p.P95, p.P99)
}

func cpu(m map[string]float64, k string) string {
	v, ok := m[k]
	if !ok {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", v)
}
