package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSysColorToDriverColor(t *testing.T) {
	tests := []struct {
		ref  uint32
		want driver.Color
	}{
		// Win32 COLORREF is 0x00BBGGRR.
		{0x00000000, driver.RGB(0x000000)},
		{0x00ffffff, driver.RGB(0xffffff)},
		{0x00e9f5ff, driver.RGB(0xfff5e9)}, // Desert window background (#fff5e9)
		{0x0000333d, driver.RGB(0x3d3300)}, // R=0x3d, G=0x33, B=0x00
		{0x00ff8000, driver.RGB(0x0080ff)}, // R=0x00, G=0x80, B=0xff
		{0xaa112233, driver.RGB(0x332211)}, // high byte ignored, always opaque
	}
	for _, tc := range tests {
		if got := sysColorToDriverColor(tc.ref); got != tc.want {
			t.Errorf("sysColorToDriverColor(0x%08x) = 0x%08x, want 0x%08x", tc.ref, got, tc.want)
		}
	}
}

func TestWindowsContrastColorsDisabledOrNil(t *testing.T) {
	called := false
	got := windowsContrastColors(false, func(int32) uint32 {
		called = true
		return 0
	})
	if got != nil {
		t.Fatalf("windowsContrastColors(false, ...) = %+v, want nil", got)
	}
	if called {
		t.Fatal("sysColor was called when highContrast is false")
	}
	if got := windowsContrastColors(true, nil); got != nil {
		t.Fatalf("windowsContrastColors(true, nil) = %+v, want nil", got)
	}
}

func TestWindowsContrastColorsMappingAndThemeSwitch(t *testing.T) {
	// Windows Desert-like palette (COLORREF = 0x00BBGGRR).
	desert := map[int32]uint32{
		sysColorWindow:        0x00f0faff, // #fffaf0
		sysColorWindowText:    0x0000333d, // #3d3300
		sysColorHighlight:     0x00474e90, // #904e47
		sysColorHighlightText: 0x00ffffff, // #ffffff
		sysColorBtnFace:       0x00e0f0ff, // #fff0e0
		sysColorBtnText:       0x00102030, // #302010
		sysColorGrayText:      0x00676767, // #676767
		sysColorHotLight:      0x00990000, // #000099
	}
	got := windowsContrastColors(true, func(idx int32) uint32 { return desert[idx] })
	want := driver.ContrastColors{
		Window:        driver.RGB(0xfffaf0),
		WindowText:    driver.RGB(0x3d3300),
		Highlight:     driver.RGB(0x904e47),
		HighlightText: driver.RGB(0xffffff),
		ButtonFace:    driver.RGB(0xfff0e0),
		ButtonText:    driver.RGB(0x302010),
		DisabledText:  driver.RGB(0x676767),
		Link:          driver.RGB(0x000099),
	}
	if got == nil || *got != want {
		t.Fatalf("desert contrast colors = %+v, want %+v", got, want)
	}

	// Switching to a second contrast theme (Aquatic-like dark palette) produces
	// a distinct Environment so updateEnvironment pushes the new colors.
	aquatic := map[int32]uint32{
		sysColorWindow:        0x00202020, // #202020
		sysColorWindowText:    0x00ffffff, // #ffffff
		sysColorHighlight:     0x00f5e38e, // #8ee3f5
		sysColorHighlightText: 0x00262626, // #262626
		sysColorBtnFace:       0x00202020, // #202020
		sysColorBtnText:       0x00ffffff, // #ffffff
		sysColorGrayText:      0x00a6a6a6, // #a6a6a6
		sysColorHotLight:      0x00f5d475, // #75d4f5
	}
	next := windowsContrastColors(true, func(idx int32) uint32 { return aquatic[idx] })
	if next == nil {
		t.Fatal("aquatic contrast colors = nil, want non-nil")
	}

	envOff := driver.Environment{OS: driver.OSWindows}
	envDesert := driver.Environment{OS: driver.OSWindows, IncreaseContrast: true, ContrastColors: got}
	envAquatic := driver.Environment{OS: driver.OSWindows, IncreaseContrast: true, ContrastColors: next}

	if envOff.Equal(envDesert) {
		t.Fatal("Environment.Equal failed to distinguish contrast theme off vs on")
	}
	if envDesert.Equal(envAquatic) {
		t.Fatal("Environment.Equal failed to distinguish two different contrast themes")
	}
	if !envAquatic.Equal(driver.Environment{
		OS:               driver.OSWindows,
		IncreaseContrast: true,
		ContrastColors:   windowsContrastColors(true, func(idx int32) uint32 { return aquatic[idx] }),
	}) {
		t.Fatal("Environment.Equal returned false for identical contrast colors")
	}
}

func TestIsContrastThemeChangeMessage(t *testing.T) {
	for _, msg := range []uint32{wmSysColorChange, wmSettingChange, wmThemeChanged} {
		if !isContrastThemeChangeMessage(msg) {
			t.Errorf("isContrastThemeChangeMessage(0x%04x) = false, want true", msg)
		}
	}
	for _, msg := range []uint32{0x0000, 0x0005, 0x000F, wmDwmColorChanged} {
		if isContrastThemeChangeMessage(msg) {
			t.Errorf("isContrastThemeChangeMessage(0x%04x) = true, want false", msg)
		}
	}
}
