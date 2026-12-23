package driver

import (
	"fmt"
	"strings"
	"time"
)

// NamedPhase pairs a commit phase's name with its duration.
type NamedPhase struct {
	Name     string
	Duration time.Duration
}

// CommitPhases holds the core's time in one or more commits, split into
// consecutive non-overlapping phases whose sum is Total. Typesetting run inside
// another phase is moved into Text so nothing is counted twice.
type CommitPhases struct {
	// Apply is pre-commit engine work (applying events or ops before commit).
	// Tree.TakeCommitPhases leaves it zero; the engine fills it when timed.
	Apply time.Duration
	// Components is component callbacks and lazy placeholder builds run during
	// the commit.
	Components time.Duration
	// Flush is pre-layout resolution: focus/pointer/relation states, classes,
	// inherited text styles and scroll anchoring.
	Flush time.Duration
	// Layout is box layout, container queries, attachments, headers, overlays,
	// followers, sticky cells and canvas sizing.
	Layout time.Duration
	// Cull is view pacing and scroll viewport culling.
	Cull time.Duration
	// Lists is virtualized list window updates, cell binding and list flushes.
	Lists time.Duration
	// Text is text preparation, measurement and final text layout moved from
	// whichever phase ran it.
	Text time.Duration
	// Commands is command flushing, pointer locks, keymap, status bar, page
	// head, history, menus and window background updates.
	Commands time.Duration
	// Mount is mount-item emission, moves, animations, shared-element matches,
	// releases, deletes and batch finalization.
	Mount time.Duration
}

// Total returns the sum of all phases.
func (p CommitPhases) Total() time.Duration {
	return p.Apply + p.Components + p.Flush + p.Layout + p.Cull + p.Lists + p.Text + p.Commands + p.Mount
}

// Named returns the phases with their names in commit order.
func (p CommitPhases) Named() [9]NamedPhase {
	return [9]NamedPhase{
		{Name: "apply", Duration: p.Apply},
		{Name: "components", Duration: p.Components},
		{Name: "flush", Duration: p.Flush},
		{Name: "layout", Duration: p.Layout},
		{Name: "cull", Duration: p.Cull},
		{Name: "lists", Duration: p.Lists},
		{Name: "text", Duration: p.Text},
		{Name: "commands", Duration: p.Commands},
		{Name: "mount", Duration: p.Mount},
	}
}

// Add returns the componentwise sum of p and other.
func (p CommitPhases) Add(other CommitPhases) CommitPhases {
	p.Apply += other.Apply
	p.Components += other.Components
	p.Flush += other.Flush
	p.Layout += other.Layout
	p.Cull += other.Cull
	p.Lists += other.Lists
	p.Text += other.Text
	p.Commands += other.Commands
	p.Mount += other.Mount
	return p
}

// FormatLine formats p as a compact trace line: "apply 0µs, components 0µs, ...".
func (p CommitPhases) FormatLine() string {
	var b strings.Builder
	for i, ph := range p.Named() {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s %dµs", ph.Name, ph.Duration.Microseconds())
	}
	return b.String()
}

// WorkCounts tracks the core's cumulative work and cache hit/miss counts.
type WorkCounts struct {
	// Commits is the number of non-empty commits produced.
	Commits uint64
	// MountItems is the total mount items emitted.
	MountItems uint64
	// Layouts is the number of node layouts computed on a cache miss.
	Layouts uint64
	// LayoutCacheHits is the number of node layout queries answered from cache.
	LayoutCacheHits uint64
	// TextMeasures is the number of text measurements computed by the engine.
	TextMeasures uint64
	// TextCacheHits is the number of text measurements answered from cache.
	TextCacheHits uint64
	// TextPrepares is the number of texts prepared by the text engine.
	TextPrepares uint64
	// TextPreparedHits is the number of texts that reused a shared PreparedText.
	TextPreparedHits uint64
	// TextLayoutShared is the number of final TextLayouts reused from cache.
	TextLayoutShared uint64
	// StyleCacheHits is the number of class style resolutions served from cache.
	StyleCacheHits uint64
	// StyleCacheMisses is the number of class style resolutions computed.
	StyleCacheMisses uint64
	// ListBinds is the number of virtualized list cells bound.
	ListBinds uint64
}

func satSub(a, b uint64) uint64 {
	if a <= b {
		return 0
	}
	return a - b
}

// Since returns the work done between earlier and w.
func (w WorkCounts) Since(earlier WorkCounts) WorkCounts {
	return WorkCounts{
		Commits:          satSub(w.Commits, earlier.Commits),
		MountItems:       satSub(w.MountItems, earlier.MountItems),
		Layouts:          satSub(w.Layouts, earlier.Layouts),
		LayoutCacheHits:  satSub(w.LayoutCacheHits, earlier.LayoutCacheHits),
		TextMeasures:     satSub(w.TextMeasures, earlier.TextMeasures),
		TextCacheHits:    satSub(w.TextCacheHits, earlier.TextCacheHits),
		TextPrepares:     satSub(w.TextPrepares, earlier.TextPrepares),
		TextPreparedHits: satSub(w.TextPreparedHits, earlier.TextPreparedHits),
		TextLayoutShared: satSub(w.TextLayoutShared, earlier.TextLayoutShared),
		StyleCacheHits:   satSub(w.StyleCacheHits, earlier.StyleCacheHits),
		StyleCacheMisses: satSub(w.StyleCacheMisses, earlier.StyleCacheMisses),
		ListBinds:        satSub(w.ListBinds, earlier.ListBinds),
	}
}

// Add returns the componentwise sum of w and other.
func (w WorkCounts) Add(other WorkCounts) WorkCounts {
	w.Commits += other.Commits
	w.MountItems += other.MountItems
	w.Layouts += other.Layouts
	w.LayoutCacheHits += other.LayoutCacheHits
	w.TextMeasures += other.TextMeasures
	w.TextCacheHits += other.TextCacheHits
	w.TextPrepares += other.TextPrepares
	w.TextPreparedHits += other.TextPreparedHits
	w.TextLayoutShared += other.TextLayoutShared
	w.StyleCacheHits += other.StyleCacheHits
	w.StyleCacheMisses += other.StyleCacheMisses
	w.ListBinds += other.ListBinds
	return w
}

// FormatLine formats w as a compact trace summary line.
func (w WorkCounts) FormatLine() string {
	return fmt.Sprintf("layouts %d computed / %d cached, texts %d measured / %d cached (%d prepared, %d layouts shared), class styles %d resolved / %d cached, %d list cells bound",
		w.Layouts, w.LayoutCacheHits, w.TextMeasures, w.TextCacheHits, w.TextPrepares, w.TextLayoutShared, w.StyleCacheMisses, w.StyleCacheHits, w.ListBinds)
}
