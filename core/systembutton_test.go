package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestSystemButtonProps sends UIKit's button what its look needs: a symbol beside its icon, no room at its end, and semibold text for the large prominent one alone.
func TestSystemButtonProps(t *testing.T) {
	for name, c := range map[string]struct {
		button   SystemButton
		symbol   any
		flush    bool
		semibold bool
	}{
		"zero":            {SystemButton{Text: "Go"}, nil, false, false},
		"symbol":          {SystemButton{Text: "Share", Symbol: "square.and.arrow.up"}, "square.and.arrow.up", false, false},
		"flush":           {SystemButton{Text: "main", Variant: SystemButtonPlain, FlushEnd: true}, nil, true, false},
		"large":           {SystemButton{Text: "Later", Size: "large"}, nil, false, false},
		"prominent":       {SystemButton{Text: "Go", Variant: SystemButtonProminent}, nil, false, false},
		"large prominent": {SystemButton{Text: "Build", Variant: SystemButtonProminent, Size: "large"}, nil, false, true},
	} {
		c.button.TestID = "button"
		h := newHost(t, Size{Width: 300, Height: 300}, nil)
		h.tree.SetEnvironment(Environment{OS: OSIOS, Idiom: IdiomPhone})
		h.tree.Mount(func(*Scope) Node { return c.button })
		b := h.commit()
		id := h.find("button").id
		var props map[string]any
		for _, it := range b.Items {
			if it.Kind == driver.ItemNative && it.ID == id {
				props = it.Native().Props
			}
		}
		if props["symbol"] != c.symbol || props["flushEnd"] != c.flush || props["semibold"] != c.semibold {
			t.Errorf("%s: %v", name, props)
		}
	}
}

// TestAndroidSystemControlsAvailabilityAndPalette checks that SystemButton, SystemSegmented and SystemProgress mount on Android (with dynamic colors and light/dark appearance), while SystemSpinner stays iOS-only and simulated Android shows nothing.
func TestAndroidSystemControlsAvailabilityAndPalette(t *testing.T) {
	colors := DynamicColors{
		Light: ColorScheme{
			Primary: RGB(0x6750a4), OnPrimary: RGB(0xffffff),
			SecondaryContainer: RGB(0xe8def8), OnSecondaryContainer: RGB(0x1d192b),
			Surface: RGB(0xfef7ff), OnSurface: RGB(0x1d1b20),
			Outline: RGB(0x79747e), OutlineVariant: RGB(0xcac4d0),
		},
		Dark: ColorScheme{
			Primary: RGB(0xd0bcff), OnPrimary: RGB(0x381e72),
			SecondaryContainer: RGB(0x4a4458), OnSecondaryContainer: RGB(0xe8def8),
			Surface: RGB(0x141218), OnSurface: RGB(0xe6e0e9),
			Outline: RGB(0x938f99), OutlineVariant: RGB(0x49454f),
		},
	}

	var btnAvail, segAvail, progAvail, spinAvail bool
	h := newHost(t, Size{Width: 320, Height: 480}, nil)
	h.tree.SetEnvironment(Environment{OS: OSAndroid, Idiom: IdiomPhone, Dark: true, DynamicColors: &colors})
	h.tree.Mount(func(cx *Scope) Node {
		theme := DefaultTheme()
		theme.Dynamic = true
		cx.SetTheme(theme)
		btnAvail = SystemButtonAvailable(cx)
		segAvail = SystemSegmentedAvailable(cx)
		progAvail = SystemProgressAvailable(cx)
		spinAvail = SystemSpinnerAvailable(cx)
		return Group{
			SystemButton{Text: "Primary", Variant: SystemButtonProminent, TestID: "primary"},
			SystemButton{Text: "Secondary", Variant: SystemButtonGlass, TestID: "secondary"},
			SystemButton{Text: "Danger", Variant: SystemButtonGlass, Tint: func() Color { return ColorDanger }, TestID: "danger"},
			SystemSegmented{
				Segments: func() []SystemSegment { return []SystemSegment{{Label: "Day"}, {Label: "Week"}} },
				Selected: func() int { return 1 },
				Label:    "Period",
				TestID:   "seg",
			},
			SystemProgress{Value: func() float64 { return 0.6 }, Label: "Upload", TestID: "prog"},
			SystemSpinner{TestID: "spin"},
		}
	})
	b := h.commit()
	if !btnAvail || !segAvail || !progAvail || spinAvail {
		t.Fatalf("availability on Android = (btn=%v seg=%v prog=%v spin=%v), want (true true true false)", btnAvail, segAvail, progAvail, spinAvail)
	}
	propsOf := func(testID string) (string, map[string]any) {
		t.Helper()
		id := h.find(testID).id
		for _, it := range b.Items {
			if it.Kind == driver.ItemNative && it.ID == id {
				return it.Native().Component, it.Native().Props
			}
		}
		return "", nil
	}
	comp, prim := propsOf("primary")
	if comp != driver.ButtonComponent || prim["tint"] != colors.Dark.Primary || prim["onTint"] != colors.Dark.OnPrimary || prim["dark"] != true {
		t.Fatalf("primary button = %q %v", comp, prim)
	}
	comp, sec := propsOf("secondary")
	if comp != driver.ButtonComponent || sec["container"] != colors.Dark.SecondaryContainer || sec["onContainer"] != colors.Dark.OnSecondaryContainer {
		t.Fatalf("secondary button = %q %v", comp, sec)
	}
	comp, dng := propsOf("danger")
	if comp != driver.ButtonComponent || dng["container"] != DefaultTheme().Dark.Danger.Faded(0.14) || dng["onContainer"] != Color(0) {
		t.Fatalf("danger button = %q %v", comp, dng)
	}
	comp, seg := propsOf("seg")
	if comp != driver.SegmentedComponent || seg["selectedContainer"] != colors.Dark.SecondaryContainer ||
		seg["selectedContent"] != colors.Dark.OnSecondaryContainer || seg["content"] != colors.Dark.OnSurface ||
		seg["outline"] != colors.Dark.Outline || seg["dark"] != true {
		t.Fatalf("segmented = %q %v", comp, seg)
	}
	comp, prog := propsOf("prog")
	if comp != driver.ProgressComponent || prog["tint"] != colors.Dark.Primary || prog["track"] != colors.Dark.SecondaryContainer || prog["dark"] != true {
		t.Fatalf("progress = %q %v", comp, prog)
	}
	if spinComp, _ := propsOf("spin"); spinComp != "" {
		t.Fatalf("spinner mounted %q on Android, want none", spinComp)
	}

	// Simulated Android (web preview) mounts no native system controls.
	sim := newHost(t, Size{Width: 320, Height: 480}, nil)
	sim.tree.SetEnvironment(Environment{OS: OSAndroid, Idiom: IdiomPhone, Simulated: true})
	var simAvail bool
	sim.tree.Mount(func(cx *Scope) Node {
		simAvail = SystemButtonAvailable(cx) || SystemSegmentedAvailable(cx) || SystemProgressAvailable(cx)
		return SystemButton{Text: "Go", TestID: "go"}
	})
	sim.commit()
	if simAvail {
		t.Fatal("simulated Android reported system controls available")
	}
}

// TestAndroidSystemButtonMenuOpensPopup verifies that pressing a SystemButton with Menu on Android opens a native PopupMenu below the button and runs the chosen item.
func TestAndroidSystemButtonMenuOpensPopup(t *testing.T) {
	chosen := ""
	h := newHost(t, Size{Width: 300, Height: 300}, nil)
	h.tree.SetEnvironment(Environment{OS: OSAndroid, Idiom: IdiomPhone})
	h.tree.Mount(func(*Scope) Node {
		return SystemButton{
			Text:   "More",
			TestID: "more",
			Style:  Style{Width: Pt(100), Height: Pt(40)},
			Menu: func() []MenuItem {
				return []MenuItem{{Label: "Rename", OnSelect: func() { chosen = "rename" }}}
			},
		}
	})
	h.commit()
	id := h.find("more").id
	h.tree.Dispatch(driver.Event{Kind: driver.EventNative, ID: id, Text: "press"})
	b := h.commit()
	popup := command(b, driver.ItemPopupMenu)
	if popup == nil || len(popup.Menu()) != 1 || popup.Menu()[0].Label != "Rename" {
		t.Fatalf("popup = %+v", popup)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventMenu, Count: popup.Menu()[0].ID})
	if chosen != "rename" {
		t.Fatalf("chosen = %q, want rename", chosen)
	}
}
