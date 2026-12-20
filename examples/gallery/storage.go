package main

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"strconv"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"

	"github.com/nsgo-dev/nsgo/examples/gallery/locales"
	"github.com/nsgo-dev/nsgo/ui"
)

// Storage keys of the demo.
const (
	launchesKey = "launches"
	noteKey     = "note"
)

// storageDemo is Scope.Storage: a count of this demo's openings, a note
// saved as it is typed and every key the app keeps (the gallery's own last
// demo among them), all still there after a restart. Reads are synchronous
// and subscribe to changes.
func storageDemo(cx *core.Scope) core.Node {
	tr := locales.For(cx)
	store := cx.Storage()
	saved := core.NewSignal(cx, "")
	launches := core.Untracked(cx, func() int {
		v, _ := store.GetItem(launchesKey)
		n, _ := strconv.Atoi(v)
		return n + 1
	})
	store.SetItem(launchesKey, strconv.Itoa(launches))
	shown := core.NewSignal(cx, launches)
	note := func() string { v, _ := store.GetItem(noteKey); return v }

	write := func(text string) {
		var err error
		if text != "" {
			err = store.SetItem(noteKey, text)
		} else {
			store.RemoveItem(noteKey)
		}
		if err != nil {
			saved.Set("failed")
		} else {
			saved.Set("saved")
		}
	}

	clearAll := func() {
		base.ShowAlertDialog(cx, base.AlertDialog{
			Title:       tr.StorageClearTheStorage(),
			Description: tr.StorageRemovesEveryKeyTheGallery(),
			Actions: []core.AlertAction{
				{Label: tr.StorageCancel(), Role: core.AlertCancel},
				{Label: tr.StorageClear(), Role: core.AlertDestructive},
			},
			CloseOnEscape: core.ToggleOn, CloseOnBackdropPress: core.ToggleOn,
		}, func(label string) {
			if label != tr.StorageClear() {
				return
			}
			store.Clear()
			shown.Set(0)
			saved.Set("")
		})
	}

	launchesCard := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		return Card{Title: tr.StorageLaunches(), Description: tr.StorageCountedEachTimeThisDemo(), Actions: []core.Node{ui.Badge{Text: tr.StorageKept(), Variant: ui.BadgeSuccess}}, Children: []core.Node{
			Figure{Value: func() string { return strconv.Itoa(shown.Get()) }, Note: func() string {
				if shown.Get() == 1 {
					return "opening"
				}
				return "openings"
			}},
			core.Text{ContentFunc: func() string { return fmt.Sprintf("SetItem(%q, %q)", launchesKey, strconv.Itoa(shown.Get())) }, Style: core.Style{FontSize: 12, FontFamily: ui.Mono}.WithColor(core.ColorTextMuted)},
		}}
	}

	noteCard := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		return Card{Title: tr.StorageNote(), Description: tr.StorageSavedAsYouTypeBack(), Children: []core.Node{
			ui.Field{Multiline: true, Value: note, OnChange: write, Placeholder: tr.StorageWriteSomethingThenComeBack(),
				Label: tr.StorageNote(), TestID: "note", Style: core.Style{Height: core.Pt(120), Padding: core.Edges{Top: 12, Right: 14, Bottom: 12, Left: 14}}},
			core.HStack(
				core.Style{Gap: 6, MinHeight: core.Pt(16)},
				core.Show{When: func() bool { return saved.Get() == "saved" }, Then: func(*core.Scope) core.Node {
					return core.Icon{SVGFunc: lucide.Check, Style: core.Style{Width: core.Pt(14), Height: core.Pt(14)}.WithColor(core.ColorSuccess)}
				}},
				core.Text{ContentFunc: func() string {
					return map[string]string{"": "", "saved": tr.StorageSaved(), "failed": tr.StorageNotSaved()}[saved.Get()]
				}, Style: core.Style{FlexGrow: 1, FontSize: 12}, StyleFunc: func() core.Style {
					switch saved.Get() {
					case "failed":
						return core.Style{}.WithColor(core.ColorDanger)
					case "saved":
						return core.Style{}.WithColor(core.ColorSuccess)
					}
					return core.Style{}.WithColor(ui.ColorFaint)
				}},
				core.Text{ContentFunc: func() string { return tr.StorageChars(len([]rune(note()))) }, Style: core.Style{FontSize: 12}.WithColor(ui.ColorFaint)},
			),
		}}
	}

	type entry struct {
		key    string
		length int
	}
	entries := func() []entry {
		var out []entry
		for _, k := range store.Keys() {
			v, _ := store.GetItem(k)
			out = append(out, entry{k, len(v)})
		}
		return out
	}
	keysCard := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		total := func() int {
			n := 0
			for _, e := range entries() {
				n += len(e.key) + e.length
			}
			return n
		}
		return Card{Title: tr.StorageStoredKeys(), Description: tr.StorageKeysAndEachValueS(), Children: []core.Node{
			core.Show{When: func() bool { return len(store.Keys()) > 0 }, Else: func(*core.Scope) core.Node { return Caption{Label: tr.StorageNothingStored()} },
				Then: func(*core.Scope) core.Node {
					return core.VStack(
						core.Style{},
						core.Each(entries, func(e entry) string { return e.key },
							func(cx *core.Scope, e func() entry, i func() int) core.Node {
								return core.Dynamic(func(*core.Scope) core.Node {
									return Row{First: i() == 0, Children: []core.Node{
										core.Text{ContentFunc: func() string { return e().key }, MaxLines: 1, Style: core.Style{FlexGrow: 1, FontSize: 13, FontFamily: ui.Mono}.WithColor(core.ColorText)},
										core.Text{ContentFunc: func() string { return tr.StorageChars(e().length) }, Style: core.Style{FontSize: 13}.WithColor(core.ColorTextMuted)},
									}}
								})
							}),
					)
				}},
			core.Text{ContentFunc: func() string { return tr.StorageKeysChars(len(store.Keys()), total()) }, Style: core.Style{FontSize: 13}.WithColor(ui.ColorFaint)},
			ui.Button{Text: tr.StorageClearAll(), Variant: ui.ButtonSecondary, Disabled: func() bool { return len(store.Keys()) == 0 }, OnPress: clearAll},
			core.Text{Content: tr.StorageTheDataStaysOnThis(), Style: core.Style{FontSize: 12}.WithColor(ui.ColorFaint)},
		}}
	}

	dirsCard := func(cx *core.Scope) core.Node {
		tr := locales.For(cx)
		dir := func(d string) string {
			if d == "" {
				return tr.StorageNoneOnThisTarget()
			}
			return d
		}
		return Card{Title: tr.StorageAppDirectories(), Description: tr.StorageDatadirCachedirAndLogsdirNamedBy(), Children: []core.Node{
			Caption{Label: tr.StorageData()},
			Code{Text: dir(cx.DataDir())},
			Caption{Label: tr.StorageCache()},
			Code{Text: dir(cx.CacheDir())},
			Caption{Label: tr.StorageLogs()},
			Code{Text: dir(cx.LogsDir())},
		}}
	}

	return demoPage(cx, pageProps{}, launchesCard, noteCard, keysCard, dirsCard)
}
